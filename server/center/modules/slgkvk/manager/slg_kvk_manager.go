package manager

import (
	"fmt"
	"log/slog"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/center/modules/mail"
	"simplegoactor/server/center/modules/rank"
	kvkactor "simplegoactor/server/center/modules/slgkvk/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/common/xls"
)

const (
	KvkPhaseIdle      int32 = 0 //休战期：等待下一赛季开启
	KvkPhasePreview   int32 = 1 //预告期：展示下届 KvK 匹配区服与开战倒计时
	KvkPhasePreparing int32 = 2 //备战期：开放备战动员与战区集结准备
	KvkPhaseFighting  int32 = 3 //激战期：开放进入 1001 跨服战场争夺王座与积分
	KvkPhaseSettling  int32 = 4 //结算期：节流分批返乡并按三榜发放赛季结算奖励
)

/*
负责 KvK 五阶段赛程驱动、跨服分片节流返乡与赛季奖励发件
*/
type SlgKvkManager struct {
	rankService *rank.RankService `inject:""` //维护 KvK 跨服个人、联盟与区服内存跳表三榜
	mailService *mail.MailService `inject:""` //处理玩家跨服邮件发送、查询、已读、领奖与删除
}

/*
功能: firstSeasonCfg 读取 Luban 配置表中的首个 KvK 赛季配置定义
*/
func (slgKvkManager *SlgKvkManager) firstSeasonCfg() *xls.SlgKvkConfig {
	// 1. 优先从 Luban 配置表读取首个 KvK 赛季定义
	list := config.Tables().TbSlgKvkConfig.GetDataList()
	if len(list) > 0 {
		return list[0]
	}

	// 2. 配置缺失时返回内置默认第一赛季兜底参数
	return &xls.SlgKvkConfig{
		SeasonId:         1,
		Name:             "第一赛季·王座争霸",
		CrossBlockId:     1,
		PreviewSec:       3600,
		PreparingSec:     3600,
		FightingSec:      86400,
		SettlingSec:      1800,
		Top1RewardItemId: 50502,
		Top1RewardCount:  10,
		PartRewardItemId: 50003,
		PartRewardCount:  3,
	}
}

/*
功能: ensureLoaded 若 Actor 内存状态尚未加载则从 MongoDB 懒加载持久化数据
*/
func (slgKvkManager *SlgKvkManager) ensureLoaded(state *kvkactor.SlgKvkSupervisorActorState) {
	// 1. 已加载则直接返回，否则优先从 MongoDB 恢复跨服战区状态文档
	if state.Loaded {
		return
	}
	state.Loaded = true
	cfg := slgKvkManager.firstSeasonCfg()
	if mongo.Db.DbKvkState != nil {
		if doc, err := mongo.Db.DbKvkState.FindOne(cfg.CrossBlockId); err == nil && doc != nil {
			state.State = doc
			return
		}
	}

	// 2. 数据库无历史记录时按首赛季配置创建休战期初始文档并落盘
	nowMs := clock.NowMillis()
	state.State = &db.DbKvkState{
		CrossBlockID: cfg.CrossBlockId,
		SeasonID:     cfg.SeasonId,
		SeasonName:   cfg.Name,
		Phase:        KvkPhaseIdle,
		PhaseStartMs: nowMs,
		PhaseEndMs:   0,
		UpdatedAt:    nowMs,
	}
	slgKvkManager.persistState(state.State)
}

/*
功能: persistState 将 Actor 内存状态持久化写入 MongoDB
*/
func (slgKvkManager *SlgKvkManager) persistState(doc *db.DbKvkState) {
	if mongo.Db.DbKvkState == nil || doc == nil {
		return
	}
	doc.UpdatedAt = clock.NowMillis()
	_ = mongo.Db.DbKvkState.Replace(doc.CrossBlockID, doc)
}

/*
功能: phaseDurationMs 获取指定 KvK 赛季阶段的配置持续时长（毫秒）
*/
func (slgKvkManager *SlgKvkManager) phaseDurationMs(phase int32) int64 {
	// 1. 加载当前赛季配置并按阶段编号换算对应持续毫秒数
	cfg := slgKvkManager.firstSeasonCfg()
	switch phase {
	case KvkPhasePreview:
		return int64(cfg.PreviewSec) * 1000
	case KvkPhasePreparing:
		return int64(cfg.PreparingSec) * 1000
	case KvkPhaseFighting:
		return int64(cfg.FightingSec) * 1000
	case KvkPhaseSettling:
		return int64(cfg.SettlingSec) * 1000
	default:
		return 0
	}
}

/*
功能: phaseLabel 返回 KvK 赛季阶段编号对应的中文名称标签
*/
func phaseLabel(phase int32) string {
	// 1. 按赛季阶段枚举值映射对应的中文展示名称
	switch phase {
	case KvkPhaseIdle:
		return "休战期"
	case KvkPhasePreview:
		return "预告期"
	case KvkPhasePreparing:
		return "备战期"
	case KvkPhaseFighting:
		return "激战期"
	case KvkPhaseSettling:
		return "结算期"
	default:
		return "未知阶段"
	}
}

/*
功能: buildSectorScores 从全局 db_sector 动态初始化或补齐各常规服在 KvK 赛季中的区服总积分统计结构
*/
func (slgKvkManager *SlgKvkManager) buildSectorScores() []*clientpb.SlgKvkSectorScore {
	// 1. 从排行榜服务导出已有积分的区服阵营统计映射
	_, sectors := slgKvkManager.rankService.ExportSnapshot()
	byID := make(map[int32]*clientpb.SlgKvkSectorScore, len(sectors))
	for _, sectorMeta := range sectors {
		byID[sectorMeta.SectorID] = &clientpb.SlgKvkSectorScore{
			SectorId:   sectorMeta.SectorID,
			SectorName: sectorMeta.Name,
			Score:      sectorMeta.Score,
			TotalKills: sectorMeta.Kills,
		}
	}

	// 2. 结合全局 db_sector 补齐零分区服与最新区服展示名称
	if mongo.Db.DbSector != nil {
		if sectorDocs, err := mongo.Db.DbSector.FindMany(mongo.All[db.DbSector](), mongo.NoSort[db.DbSector](), 200); err == nil && len(sectorDocs) > 0 {
			for _, sectorDoc := range sectorDocs {
				if existing, ok := byID[sectorDoc.SectorID]; ok {
					if sectorDoc.Name != "" {
						existing.SectorName = sectorDoc.Name
					}
				} else {
					byID[sectorDoc.SectorID] = &clientpb.SlgKvkSectorScore{
						SectorId:   sectorDoc.SectorID,
						SectorName: sectorDoc.Name,
					}
				}
			}
		}
	}

	// 3. 按区服ID升序整理区服积分列表并返回
	out := make([]*clientpb.SlgKvkSectorScore, 0, len(byID))
	for _, sectorScore := range byID {
		out = append(out, sectorScore)
	}
	sort.Slice(out, func(leftIndex, rightIndex int) bool {
		return out[leftIndex].GetSectorId() < out[rightIndex].GetSectorId()
	})
	return out
}

/*
功能: transitionToPhase 推动 KvK 赛季状态机切换至目标阶段并触发广播或返乡逻辑
*/
func (slgKvkManager *SlgKvkManager) transitionToPhase(state *kvkactor.SlgKvkSupervisorActorState, targetPhase int32) {
	// 1. 切换阶段号与起止时间戳，进入休战期时推进赛季并重置三榜
	doc := state.State
	nowMs := clock.NowMillis()
	doc.Phase = targetPhase
	doc.PhaseStartMs = nowMs
	dur := slgKvkManager.phaseDurationMs(targetPhase)
	if dur > 0 {
		doc.PhaseEndMs = nowMs + dur
	} else {
		doc.PhaseEndMs = 0
	}
	if targetPhase == KvkPhasePreview || targetPhase == KvkPhasePreparing {
		doc.Settled = false
	}
	if targetPhase == KvkPhaseIdle {
		doc.SeasonID++
		doc.Settled = false
		slgKvkManager.rankService.ResetAll()
	}

	// 2. 组装全服公告并在进入结算期时触发奖励邮件与防雪崩分批返乡
	notice := fmt.Sprintf("KvK 跨服王座争霸进入【%s】！", phaseLabel(targetPhase))
	if targetPhase == KvkPhaseFighting {
		notice = "KvK 跨服激战期正式开启！各常规服领主可前往 1001 跨服战场争夺帝国王座！"
	} else if targetPhase == KvkPhaseSettling {
		notice = "KvK 激战期已结束，进入结算期！正在安全分批送返全部领主并发放赛季三榜奖励邮件。"
		if !doc.Settled {
			doc.Settled = true
			slgKvkManager.settleRewardsAndLaunchBatchReturn()
		}
	}
	slgKvkManager.persistState(doc)

	// 3. 向全集群所有在线游戏服广播 KvK 阶段变更
	pushBytes, _ := proto.Marshal(&clientpb.SlgKvkStatePush{
		SeasonId:       doc.SeasonID,
		Phase:          doc.Phase,
		PhaseEndTimeMs: doc.PhaseEndMs,
		Notice:         notice,
		SectorScores:   slgKvkManager.buildSectorScores(),
	})
	rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
		Broadcast: true,
		MsgId:     int32(clientpb.MsgId_SLG_KVK_STATE_PUSH),
		Body:      pushBytes,
	})
}

/*
功能: settleRewardsAndLaunchBatchReturn KvK 结算期异步执行防雪崩分批返乡（每 100ms 推进 50 人）并向三榜玩家发放结算邮件
*/
func (slgKvkManager *SlgKvkManager) settleRewardsAndLaunchBatchReturn() {
	// 1. 导出个人积分榜并逐名发送赛季参与奖与榜首额外奖励邮件
	cfg := slgKvkManager.firstSeasonCfg()
	players, _ := slgKvkManager.rankService.ExportSnapshot()
	for idx, playerMeta := range players {
		rankPos := idx + 1
		atts := []*rpcpb.CenterMailAttachment{
			{ItemId: cfg.PartRewardItemId, Count: int64(cfg.PartRewardCount)},
		}
		if rankPos == 1 {
			atts = append(atts, &rpcpb.CenterMailAttachment{
				ItemId: cfg.Top1RewardItemId,
				Count:  int64(cfg.Top1RewardCount),
			})
		}
		_, _ = slgKvkManager.mailService.HandleSendMail(&rpcpb.CenterSendMailAsk{
			ReceiverId:  playerMeta.EntityID,
			Category:    int32(clientpb.MailCategory_MAIL_CATEGORY_SYSTEM),
			Title:       "KvK 跨服王座争霸赛季结算奖励",
			Content:     fmt.Sprintf("恭喜你在本赛季 KvK 跨服战中斩获 %d 积分，名列跨服个人榜第 %d 名！请查收附件奖励。", playerMeta.Score, rankPos),
			Attachments: atts,
		})
	}

	// 2. 解析 KvK 战场服ID并异步启动节流分批返乡协程（每 100ms 推进 50 人）
	kvkServerID := config.Global().SlgKvkServerId
	if kvkServerID <= 0 {
		kvkServerID = 1001
	}
	if !rpc.HasDefaultCluster() {
		return
	}
	go func() {
		for round := 0; round < 100; round++ {
			ans, err := rpc.CallGame(kvkServerID, rpcpb.GameRpcServiceClient.ForceKvkReturn, &rpcpb.GameForceKvkReturnAsk{
				BatchSize: 50,
			})
			if err != nil {
				slog.Warn("kvk settling batch return call failed", "round", round, "error", err)
				return
			}
			slog.Info("kvk settling batch return progress",
				"round", round,
				"returned", ans.GetReturnedCount(),
				"remaining", ans.GetRemainingCount(),
			)
			if ans.GetRemainingCount() <= 0 {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
}

/*
功能: HandleQueryKvkSeasonInfo 查询当前 KvK 赛季阶段、个人积分与各区服阵营总积分
*/
func (slgKvkManager *SlgKvkManager) HandleQueryKvkSeasonInfo(
	kvkActor *kvkactor.SlgKvkSupervisorActor,
	ask *rpcpb.KvkActorGetInfoAsk,
) (*rpcpb.KvkActorGetInfoAnswer, error) {
	// 1. 懒加载赛季状态并读取个人当前 KvK 积分
	slgKvkManager.ensureLoaded(kvkActor.State)
	doc := kvkActor.State.State
	kvkServerID := config.Global().SlgKvkServerId
	if kvkServerID <= 0 {
		kvkServerID = 1001
	}
	players, _ := slgKvkManager.rankService.ExportSnapshot()
	var myScore int64
	for _, playerMeta := range players {
		if playerMeta.EntityID == ask.GetPlayerId() {
			myScore = playerMeta.Score
			break
		}
	}

	// 2. 序列化客户端赛季信息响应并返回
	infoResp := &clientpb.SlgKvkInfoResp{
		Code:           clientpb.ErrorCode_ERROR_CODE_OK,
		SeasonId:       doc.SeasonID,
		SeasonName:     doc.SeasonName,
		Phase:          doc.Phase,
		PhaseEndTimeMs: doc.PhaseEndMs,
		KvkServerId:    kvkServerID,
		MyKvkScore:     myScore,
		SectorScores:   slgKvkManager.buildSectorScores(),
	}
	raw, _ := proto.Marshal(infoResp)
	return &rpcpb.KvkActorGetInfoAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleAdvanceKvkPhase GM 手动推进或切换至指定 KvK 赛程阶段
*/
func (slgKvkManager *SlgKvkManager) HandleAdvanceKvkPhase(
	kvkActor *kvkactor.SlgKvkSupervisorActor,
	ask *rpcpb.KvkActorAdvanceAsk,
) (*rpcpb.KvkActorAdvanceAnswer, error) {
	// 1. 懒加载赛季状态并确定目标切换阶段（未指定合法值则顺延至下一阶段）
	slgKvkManager.ensureLoaded(kvkActor.State)
	doc := kvkActor.State.State
	nextPhase := ask.GetTargetPhase()
	if nextPhase < 0 || nextPhase > KvkPhaseSettling {
		nextPhase = (doc.Phase + 1) % 5
	}

	// 2. 推动状态机切换阶段并返回最新阶段与提示文案
	slgKvkManager.transitionToPhase(kvkActor.State, nextPhase)
	return &rpcpb.KvkActorAdvanceAnswer{
		Ok:             true,
		Phase:          doc.Phase,
		PhaseEndTimeMs: doc.PhaseEndMs,
		Message:        fmt.Sprintf("KvK 已切换至 %s", phaseLabel(doc.Phase)),
	}, nil
}

/*
功能: HandleTickKvkSchedule 2 秒周期逻辑时钟驱动检查并自动切换到期赛程阶段
*/
func (slgKvkManager *SlgKvkManager) HandleTickKvkSchedule(
	kvkActor *kvkactor.SlgKvkSupervisorActor,
	_ *rpcpb.KvkActorTickAsk,
) (*rpcpb.KvkActorTickAnswer, error) {
	slgKvkManager.ensureLoaded(kvkActor.State)
	doc := kvkActor.State.State
	if doc.Phase != KvkPhaseIdle && doc.PhaseEndMs > 0 && clock.NowMillis() >= doc.PhaseEndMs {
		nextPhase := (doc.Phase + 1) % 5
		slgKvkManager.transitionToPhase(kvkActor.State, nextPhase)
	}
	return &rpcpb.KvkActorTickAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownKvkSupervisor 停服持久化 KvK 赛季状态并关闭 Actor
*/
func (slgKvkManager *SlgKvkManager) HandleShutdownKvkSupervisor(kvkActor *kvkactor.SlgKvkSupervisorActor) (*rpcpb.CenterKvkShutdownAnswer, error) {
	if kvkActor.State != nil && kvkActor.State.State != nil {
		slgKvkManager.persistState(kvkActor.State.State)
	}
	kvkActor.Close()
	return &rpcpb.CenterKvkShutdownAnswer{Ok: true}, nil
}
