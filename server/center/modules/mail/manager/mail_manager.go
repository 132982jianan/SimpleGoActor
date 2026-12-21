package manager

import (
	"encoding/json"
	"sort"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"

	mailactor "simplegoactor/server/center/modules/mail/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	mailsub "simplegoactor/server/common/db/subdoc/mail"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

const (
	MailOpSend   int32 = 1 //发送新邮件并异步向收件人在线服推送未读红点
	MailOpList   int32 = 2 //按分类拉取玩家跨服邮箱列表
	MailOpRead   int32 = 3 //标记单封或全部未读邮件为已读状态
	MailOpClaim  int32 = 4 //幂等核销单封或全部邮件附件并返回待发放道具清单
	MailOpDelete int32 = 5 //删除单封邮件或批量清理已读无附件邮件
)

/*
在 MailActor 邮箱内串行处理战报/侦查/采集/系统奖励邮件
*/
type MailManager struct {
	idService        *id.IDService     `inject:""` //分配全局唯一邮件雪花 ID
	mailProtoManager *MailProtoManager `inject:""` //将邮件持久化文档转换为客户端 MailItem Protobuf
}

/*
功能: ensureLoaded 若 Actor 内存状态尚未加载则从 MongoDB 懒加载持久化数据
*/
func (mailManager *MailManager) ensureLoaded(mailActor *mailactor.MailActor) {
	state := mailActor.State
	if state.Loaded {
		return
	}
	state.Loaded = true
	state.MailMap = make(map[int64]*db.DbMail)
	if mongo.Db.DbMail == nil {
		return
	}
	docs, err := mongo.Db.DbMail.FindMany(
		bson.M{"receiver_id": mailActor.ID.PlayerID},
		bson.D{{Key: "created_at", Value: -1}},
		200,
	)
	if err != nil {
		return
	}
	nowMs := clock.NowMillis()
	for _, doc := range docs {
		if doc.ExpireAt > 0 && doc.ExpireAt < nowMs {
			continue
		}
		state.MailMap[doc.MailID] = doc
	}
}

/*
功能: HandleMailOp 在 MailActor 邮箱内串行处理发件、查询、已读、幂等领奖核销与删除
*/
func (mailManager *MailManager) HandleMailOp(
	mailActor *mailactor.MailActor,
	ask *rpcpb.CenterMailOpAsk,
) (*rpcpb.CenterMailOpAnswer, error) {
	mailManager.ensureLoaded(mailActor)
	state := mailActor.State
	nowMs := clock.NowMillis()

	switch ask.GetOpType() {
	case MailOpSend:
		var req struct {
			ReceiverServer int32                    `json:"receiverServer"`
			Category       int32                    `json:"category"`
			Title          string                   `json:"title"`
			Content        string                   `json:"content"`
			ReportJSON     string                   `json:"reportJson"`
			Attachments    []mailsub.MailAttachment `json:"attachments"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		mailID, err := mailManager.idService.NextMailID()
		if err != nil {
			return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
		}
		expireDays := int64(config.Global().MailDefaultExpireDays)
		if expireDays <= 0 {
			expireDays = 30
		}
		doc := &db.DbMail{
			MailID:      mailID,
			ReceiverID:  mailActor.ID.PlayerID,
			Category:    req.Category,
			Title:       req.Title,
			Content:     req.Content,
			ReportJSON:  req.ReportJSON,
			Attachments: req.Attachments,
			Read:        false,
			Claimed:     len(req.Attachments) == 0,
			CreatedAt:   nowMs,
			ExpireAt:    nowMs + expireDays*24*3600*1000,
		}
		state.MailMap[mailID] = doc
		if mongo.Db.DbMail != nil {
			_ = mongo.Db.DbMail.Replace(mailID, doc)
		}

		// 控制邮箱容量上限（淘汰最旧已读无附件邮件）
		maxInbox := int(config.Global().MailMaxInboxCount)
		if maxInbox <= 0 {
			maxInbox = 100
		}
		if len(state.MailMap) > maxInbox {
			all := make([]*db.DbMail, 0, len(state.MailMap))
			for _, m := range state.MailMap {
				all = append(all, m)
			}
			sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt < all[j].CreatedAt })
			for _, old := range all {
				if len(state.MailMap) <= maxInbox {
					break
				}
				if old.MailID == mailID {
					continue
				}
				delete(state.MailMap, old.MailID)
				if mongo.Db.DbMail != nil {
					_, _ = mongo.Db.DbMail.DeleteOne(old.MailID)
				}
			}
		}

		// 若知晓收件人当前在线游戏服，主动推送 MailNewPush
		var unreadCount int32
		for _, m := range state.MailMap {
			if !m.Read {
				unreadCount++
			}
		}
		if req.ReceiverServer > 0 {
			pushBytes, _ := proto.Marshal(&clientpb.MailNewPush{
				Mail:        mailManager.mailProtoManager.ToClientMailItem(doc),
				UnreadCount: unreadCount,
			})
			rpc.PostGame(req.ReceiverServer, rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
				PlayerId: mailActor.ID.PlayerID,
				MsgId:    int32(clientpb.MsgId_MAIL_NEW_PUSH),
				Body:     pushBytes,
			})
		}

		payload, _ := json.Marshal(map[string]any{"mailId": mailID})
		return &rpcpb.CenterMailOpAnswer{Ok: true, Payload: payload}, nil

	case MailOpList:
		var req struct {
			Category int32 `json:"category"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		list := make([]*db.DbMail, 0, len(state.MailMap))
		var unreadCount int32
		for _, m := range state.MailMap {
			if !m.Read {
				unreadCount++
			}
			if req.Category > 0 && m.Category != req.Category {
				continue
			}
			list = append(list, m)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt > list[j].CreatedAt })
		items := make([]*clientpb.MailItem, 0, len(list))
		for _, m := range list {
			items = append(items, mailManager.mailProtoManager.ToClientMailItem(m))
		}
		respBytes, _ := proto.Marshal(&clientpb.MailListResp{
			Code:        clientpb.ErrorCode_ERROR_CODE_OK,
			Mails:       items,
			UnreadCount: unreadCount,
		})
		return &rpcpb.CenterMailOpAnswer{Ok: true, Payload: respBytes}, nil

	case MailOpRead:
		var req struct {
			MailID int64 `json:"mailId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.MailID <= 0 {
			for _, m := range state.MailMap {
				if !m.Read {
					m.Read = true
					if mongo.Db.DbMail != nil {
						_ = mongo.Db.DbMail.Replace(m.MailID, m)
					}
				}
			}
			return &rpcpb.CenterMailOpAnswer{Ok: true}, nil
		}
		m, ok := state.MailMap[req.MailID]
		if !ok {
			return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NOT_FOUND)}, nil
		}
		m.Read = true
		if mongo.Db.DbMail != nil {
			_ = mongo.Db.DbMail.Replace(m.MailID, m)
		}
		return &rpcpb.CenterMailOpAnswer{Ok: true}, nil

	case MailOpClaim:
		var req struct {
			MailID int64 `json:"mailId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		itemSum := make(map[int32]int64)
		if req.MailID <= 0 {
			for _, m := range state.MailMap {
				if m.Claimed || len(m.Attachments) == 0 {
					continue
				}
				m.Claimed = true
				m.Read = true
				for _, att := range m.Attachments {
					itemSum[att.ItemID] += att.Count
				}
				if mongo.Db.DbMail != nil {
					_ = mongo.Db.DbMail.Replace(m.MailID, m)
				}
			}
		} else {
			m, ok := state.MailMap[req.MailID]
			if !ok {
				return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NOT_FOUND)}, nil
			}
			if len(m.Attachments) == 0 {
				return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NO_ATTACHMENT)}, nil
			}
			if m.Claimed {
				return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_ALREADY_CLAIMED)}, nil
			}
			m.Claimed = true
			m.Read = true
			for _, att := range m.Attachments {
				itemSum[att.ItemID] += att.Count
			}
			if mongo.Db.DbMail != nil {
				_ = mongo.Db.DbMail.Replace(m.MailID, m)
			}
		}
		claimed := make([]mailsub.MailAttachment, 0, len(itemSum))
		for itemID, count := range itemSum {
			if count > 0 {
				claimed = append(claimed, mailsub.MailAttachment{ItemID: itemID, Count: count})
			}
		}
		payload, _ := json.Marshal(map[string]any{"claimed": claimed})
		return &rpcpb.CenterMailOpAnswer{Ok: true, Payload: payload}, nil

	case MailOpDelete:
		var req struct {
			MailID int64 `json:"mailId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.MailID <= 0 {
			for idKey, m := range state.MailMap {
				if m.Read && (m.Claimed || len(m.Attachments) == 0) {
					delete(state.MailMap, idKey)
					if mongo.Db.DbMail != nil {
						_, _ = mongo.Db.DbMail.DeleteOne(idKey)
					}
				}
			}
			return &rpcpb.CenterMailOpAnswer{Ok: true}, nil
		}
		if _, ok := state.MailMap[req.MailID]; !ok {
			return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NOT_FOUND)}, nil
		}
		delete(state.MailMap, req.MailID)
		if mongo.Db.DbMail != nil {
			_, _ = mongo.Db.DbMail.DeleteOne(req.MailID)
		}
		return &rpcpb.CenterMailOpAnswer{Ok: true}, nil
	}

	return &rpcpb.CenterMailOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
}

/*
功能: HandleMailShutdown 停服关闭 MailActor
*/
func (mailManager *MailManager) HandleMailShutdown(mailActor *mailactor.MailActor) (*rpcpb.CenterMailShutdownAnswer, error) {
	mailActor.Close()
	return &rpcpb.CenterMailShutdownAnswer{Ok: true}, nil
}
