package manager

import (
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/account"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/player/model"
)

/*
跨服玩家查询与发奖管理器（严禁直连单服库，全部通过 global.db_account 索引 + rpc.CallGame 完成）
*/
type PlayerAdminManager struct {
	authService *auth.AuthService `inject:""` //记录 GM 玩家发奖操作审计日志
}

/*
功能: HandleSearchPlayers 按账号关键字、玩家 ID 或区服号查询玩家实时摘要（跨服经 gRPC 拉取）
*/
func (playerAdminManager *PlayerAdminManager) HandleSearchPlayers(rawAccount string, playerID int64, serverID int32) ([]model.PlayerSummaryItem, error) {
	// 1. 校验全局账号索引集合并按条件检索匹配的账号文档
	if mongo.Db.DbAccount == nil {
		return nil, httputil.ServiceUnavailable("global account db unavailable")
	}
	accountSchema := mongo.Schema[db.DbAccount]()
	roleSchema := mongo.Schema[account.AccountRole]()

	var filters []mongo.Filter[db.DbAccount]
	if trimmedAccount := strings.TrimSpace(rawAccount); trimmedAccount != "" {
		filters = append(filters, mongo.Filter[db.DbAccount]{
			Doc: bson.D{{Key: "_id", Value: bson.D{{Key: "$regex", Value: trimmedAccount}, {Key: "$options", Value: "i"}}}},
		})
	}
	if playerID > 0 {
		filters = append(filters, mongo.EqElem(accountSchema, &accountSchema.Players, roleSchema, &roleSchema.PlayerID, playerID))
	}
	if serverID > 0 {
		filters = append(filters, mongo.EqElem(accountSchema, &accountSchema.Players, roleSchema, &roleSchema.CurrentServerID, serverID))
	}
	accounts, err := mongo.Db.DbAccount.FindMany(mongo.And(filters...), mongo.SortBy(mongo.Desc(accountSchema, &accountSchema.UpdatedAt)), 50)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	// 2. 逐角色通过 rpc.CallGame 实时拉取目标游戏服的完整摘要（若目标服离线则回退展示全局索引字段）
	results := make([]model.PlayerSummaryItem, 0, len(accounts))
	for _, accountDoc := range accounts {
		for _, role := range accountDoc.Players {
			if playerID > 0 && role.PlayerID != playerID {
				continue
			}
			if serverID > 0 && role.CurrentServerID != serverID {
				continue
			}
			targetServer := role.CurrentServerID
			if targetServer <= 0 {
				targetServer = role.HomeSectorID
			}
			summary := model.PlayerSummaryItem{
				PlayerID:        role.PlayerID,
				Account:         accountDoc.Account,
				Nickname:        role.Nickname,
				HomeSectorID:    role.HomeSectorID,
				CurrentServerID: targetServer,
				Online:          accountDoc.OnlinePlayerID == role.PlayerID && accountDoc.OnlineServerID == targetServer,
				CastleLevel:     role.CastleLevel,
				Power:           role.Power,
			}
			if targetServer > 0 {
				if rpcResp, rpcErr := rpc.CallGame(targetServer, rpcpb.GameRpcServiceClient.GmGetPlayerSummary, &rpcpb.GameGmGetPlayerSummaryAsk{
					PlayerId: role.PlayerID,
					Account:  accountDoc.Account,
				}); rpcErr == nil && rpcResp != nil && rpcResp.GetOk() {
					summary.Nickname = rpcResp.GetNickname()
					summary.HomeSectorID = rpcResp.GetHomeSectorId()
					summary.CurrentServerID = rpcResp.GetCurrentServerId()
					summary.InCrossServer = rpcResp.GetInCrossServer()
					summary.Online = rpcResp.GetOnline()
					summary.CastleLevel = rpcResp.GetCastleLevel()
					summary.Power = rpcResp.GetPower()
					summary.AllianceID = rpcResp.GetAllianceId()
					summary.AllianceTag = rpcResp.GetAllianceTag()
					summary.CityX = rpcResp.GetCityX()
					summary.CityY = rpcResp.GetCityY()
					summary.Stamina = rpcResp.GetStamina()
					summary.UpdatedAt = rpcResp.GetUpdatedAt()
					summary.Items = rpcResp.GetItems()
					summary.IdleTroops = rpcResp.GetIdleTroops()
				}
			}
			results = append(results, summary)
		}
	}
	return results, nil
}

/*
功能: HandleGrantPlayer 定位玩家所在游戏服并通过 rpc.CallGame 发放资源、道具、兵力或体力
*/
func (playerAdminManager *PlayerAdminManager) HandleGrantPlayer(
	principal *httputil.AdminPrincipal,
	grantRequest *model.PlayerGrantRequest,
	remoteIP string,
) (*model.PlayerGrantResponse, error) {
	// 1. 解析目标游戏服号与玩家 ID
	accountName := strings.TrimSpace(grantRequest.Account)
	targetServerID := grantRequest.ServerID
	playerID := grantRequest.PlayerID
	if accountName == "" && playerID <= 0 {
		return nil, httputil.BadRequest("account 或 playerId 至少填写一项")
	}

	if targetServerID <= 0 && accountName != "" && mongo.Db.DbAccount != nil {
		if accountDoc, err := mongo.Db.DbAccount.FindOne(accountName); err == nil && accountDoc != nil {
			if accountDoc.OnlineServerID > 0 {
				targetServerID = accountDoc.OnlineServerID
			} else if len(accountDoc.Players) > 0 {
				targetServerID = accountDoc.Players[0].CurrentServerID
			}
			if playerID == 0 && accountDoc.OnlinePlayerID > 0 {
				playerID = accountDoc.OnlinePlayerID
			} else if playerID == 0 && len(accountDoc.Players) > 0 {
				playerID = accountDoc.Players[0].PlayerID
			}
		}
	}
	if targetServerID <= 0 {
		targetServerID = 1
	}

	// 2. 若未指定自定义清单则填充默认快捷测试礼包
	items := grantRequest.Items
	troops := grantRequest.Troops
	addStamina := grantRequest.AddStamina
	if len(items) == 0 && len(troops) == 0 && addStamina == 0 {
		items = map[int32]int64{
			1001: 500000, 1002: 500000, 1003: 300000, 1004: 200000,
			50001: 20, 50002: 10, 50003: 5, 50011: 10,
			50101: 2, 50201: 2, 50202: 2, 50301: 5,
			50401: 3, 50402: 3, 50501: 20, 50502: 15,
		}
		troops = map[int32]int32{11: 3000, 21: 2000, 31: 2000, 41: 2000}
		addStamina = 100
	}

	// 3. 经 gRPC 调用目标游戏服串行发奖并写入审计日志
	targetLabel := fmt.Sprintf("s%d/%s/%d", targetServerID, accountName, playerID)
	summary := fmt.Sprintf("items=%v troops=%v stamina=%d", items, troops, addStamina)
	rpcResp, err := rpc.CallGame(targetServerID, rpcpb.GameRpcServiceClient.GmGrantPlayer, &rpcpb.GameGmGrantPlayerAsk{
		PlayerId:   playerID,
		Account:    accountName,
		Items:      items,
		Troops:     troops,
		AddStamina: addStamina,
	})
	if err != nil {
		playerAdminManager.authService.RecordAuditLog(principal.Username, "player", "player.grant", targetLabel, summary, false, err.Error(), remoteIP)
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("调用 game-%d 发奖失败: %v", targetServerID, err))
	}
	playerAdminManager.authService.RecordAuditLog(principal.Username, "player", "player.grant", targetLabel, summary, rpcResp.GetOk(), rpcResp.GetMessage(), remoteIP)
	return &model.PlayerGrantResponse{
		Ok:       rpcResp.GetOk(),
		ServerID: targetServerID,
		Message:  rpcResp.GetMessage(),
	}, nil
}
