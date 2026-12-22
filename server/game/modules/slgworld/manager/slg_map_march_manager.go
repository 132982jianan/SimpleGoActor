package manager

import (
	"encoding/json"
	"fmt"
	"math"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/world"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgbattle"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	battlemgr "simplegoactor/server/game/modules/slgbattle/manager"
	battlemodel "simplegoactor/server/game/modules/slgbattle/model"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
	rallymgr "simplegoactor/server/game/modules/slgrally/manager"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/model"
	maputil "simplegoactor/server/game/modules/slgworld/util"
)

/*
单一 SlgMapActor 大地图行军推进、14 种抵达交互、实时战斗拉起与战毕回写领域管理器（零跨块边界、零 Handover）
*/
type SlgMapMarchManager struct {
	appConfig          *config.AppConfig           `inject:""` //读取当前游戏服业务服号与运行模式（normal/kvk）
	idService          *id.IDService               `inject:""` //生成全局唯一实时战局 ID 与集结大军部队 ID
	playerService      *player.PlayerService       `inject:""` //向九宫格观察者推送实时战斗帧与敌袭告警
	slgBattleService   *slgbattle.SlgBattleService `inject:""` //异步拉起或增援独立 1Hz 实时战斗 SlgBattleActor
	slgMapManager      *SlgMapManager              `inject:""` //维护大地图全局实体/部队/AOI 索引、城防归零打飞与脏盘落库
	slgMapProtoManager *SlgMapProtoManager         `inject:""` //将部队实体转换为客户端 SlgTroopBrief 视图
}

/*
功能: HandleSpawnMapTroop 在大地图落位新出征部队并光栅化同步行军光轨
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleSpawnMapTroop(
	slgMapActor *mapactor.SlgMapActor,
	slgMapSpawnTroopAsk *rpcpb.SlgMapSpawnTroopAsk,
) (*rpcpb.SlgMapSpawnTroopAnswer, error) {
	// 1. 解析部队快照并在落位前权威校验同盟友军保护（禁止攻击/侦查自己或同联盟目标）
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	var troop db.DbSlgTroop
	if err := json.Unmarshal(slgMapSpawnTroopAsk.GetTroopJson(), &troop); err != nil {
		return &rpcpb.SlgMapSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	if maputil.IsHostileMarchType(troop.MarchType) {
		if troop.TargetObjID > 0 {
			if targetObj := mapState.ObjMap[troop.TargetObjID]; targetObj != nil && maputil.IsSameSideObj(&troop, targetObj) {
				return &rpcpb.SlgMapSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
			}
		}
		if troop.TargetTroopID > 0 {
			if targetTroop := mapState.TroopMap[troop.TargetTroopID]; targetTroop != nil && maputil.IsSameSide(&troop, targetTroop) {
				return &rpcpb.SlgMapSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
			}
		}
	}
	slgMapMarchManager.slgMapManager.AddTroopToState(mapState, &troop, true)

	// 2. 光栅化同步行军光轨、广播部队出现并触发攻城敌袭红光告警
	slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, &troop, false)
	cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, &troop)
	slgMapMarchManager.tryPushAttackWarning(mapState, &troop)

	troopBriefBytes, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(mapState, &troop))
	return &rpcpb.SlgMapSpawnTroopAnswer{Ok: true, PayloadRaw: troopBriefBytes}, nil
}

/*
功能: tryPushAttackWarning 当部队以敌对姿态攻击玩家主城时向守方推送红光告警
*/
func (slgMapMarchManager *SlgMapMarchManager) tryPushAttackWarning(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 过滤非攻城敌袭类行军并校验目标为其他玩家的合法主城
	if troop.TargetObjID <= 0 || slgMapMarchManager.playerService == nil {
		return
	}
	marchType := clientpb.SlgMarchType(troop.MarchType)
	if marchType != clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY &&
		marchType != clientpb.SlgMarchType_SLG_MARCH_RALLY_START &&
		marchType != clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE {
		return
	}
	targetObj := mapState.ObjMap[troop.TargetObjID]
	if targetObj == nil || !maputil.IsCityObjType(targetObj.ObjType) || targetObj.OwnerPlayerID <= 0 || targetObj.OwnerPlayerID == troop.OwnerPlayerID {
		return
	}
	// 2. 向守方在线玩家推送敌袭红光告警及预计到达时间
	slgMapMarchManager.playerService.PostPlayerActorPushProto(targetObj.OwnerPlayerID, clientpb.MsgId_SLG_ATTACK_WARN_PUSH, &clientpb.SlgAttackWarnPush{
		ServerId:        mapState.ServerID,
		AttackerTroopId: troop.TroopID,
		AttackerName:    troop.OwnerName,
		MarchType:       int32(marchType),
		TargetX:         targetObj.X,
		TargetY:         targetObj.Y,
		ArriveTimeMs:    troop.ArriveTimeMs,
		Active:          true,
	})
}

/*
功能: HandleRedirectMapTroop 处理自由行军中途改道、战中换目标或风筝拉扯走位指令
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleRedirectMapTroop(
	slgMapActor *mapactor.SlgMapActor,
	slgMapRedirectTroopAsk *rpcpb.SlgMapRedirectTroopAsk,
) (*rpcpb.SlgMapRedirectTroopAnswer, error) {
	// 1. 校验部队存在且归属请求玩家，集结驰援与集结大军锁定目标禁止自由改道
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := mapState.TroopMap[slgMapRedirectTroopAsk.GetTroopId()]
	if troop == nil || troop.OwnerPlayerID != slgMapRedirectTroopAsk.GetPlayerId() {
		return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
	}
	if troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN) ||
		troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_START) {
		return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
	}

	// 2. 若部队正在实时战斗中，直接将走位或切换锁定目标指令异步转发给 SlgBattleActor
	if battleID := mapState.TroopBattleID[troop.TroopID]; battleID > 0 {
		_ = actor.PostProto(
			battleactor.SlgBattleActorID{BattleID: battleID},
			&rpcpb.SlgBattleRedirectAsk{
				UnitEntityId:  troop.TroopID,
				TargetTroopId: slgMapRedirectTroopAsk.GetTargetTroopId(),
				MoveX100:      slgMapRedirectTroopAsk.GetTargetX() * 100,
				MoveY100:      slgMapRedirectTroopAsk.GetTargetY() * 100,
			},
		)
		troopBriefBytes, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop))
		return &rpcpb.SlgMapRedirectTroopAnswer{Ok: true, PayloadRaw: troopBriefBytes}, nil
	}

	// 3. 非战斗状态：清理采集占位并重新规划 A* 路线
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) && troop.TargetObjID > 0 {
		if mapState.ObjGatherTroop[troop.TargetObjID] == troop.TroopID {
			delete(mapState.ObjGatherTroop, troop.TargetObjID)
		}
	}
	targetX := slgMapRedirectTroopAsk.GetTargetX()
	targetY := slgMapRedirectTroopAsk.GetTargetY()
	marchType := int32(clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP)
	if slgMapRedirectTroopAsk.GetTargetTroopId() > 0 {
		if enemyTroop := mapState.TroopMap[slgMapRedirectTroopAsk.GetTargetTroopId()]; enemyTroop != nil {
			if maputil.IsSameSide(troop, enemyTroop) {
				return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
			}
			targetX = enemyTroop.CurX100 / 100
			targetY = enemyTroop.CurY100 / 100
		}
		marchType = int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP)
	} else if slgMapRedirectTroopAsk.GetTargetObjId() > 0 {
		if targetObj := mapState.ObjMap[slgMapRedirectTroopAsk.GetTargetObjId()]; targetObj != nil {
			targetX = targetObj.X
			targetY = targetObj.Y
			switch {
			case maputil.IsCityObjType(targetObj.ObjType):
				if maputil.IsSameSideObj(troop, targetObj) {
					return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
				}
				marchType = int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY)
			case maputil.IsResourceNodeObjType(targetObj.ObjType):
				marchType = int32(clientpb.SlgMarchType_SLG_MARCH_GATHER_RESOURCE)
			case maputil.IsDiscoveryObjType(targetObj.ObjType):
				marchType = int32(clientpb.SlgMarchType_SLG_MARCH_EXPLORE_DISCOVERY)
			case maputil.IsCapturableBuildingObjType(targetObj.ObjType):
				if maputil.IsSameSideObj(troop, targetObj) {
					return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
				}
				marchType = int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_BUILDING)
			default:
				marchType = int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER)
			}
		}
	}
	slgMapMarchManager.slgMapManager.ClearTroopAttackWarning(mapState, troop)
	slgMapMarchManager.replanTroopPath(mapState, troop, marchType, targetX, targetY, slgMapRedirectTroopAsk.GetTargetObjId(), slgMapRedirectTroopAsk.GetTargetTroopId())
	slgMapMarchManager.tryPushAttackWarning(mapState, troop)
	troopBriefBytes, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop))
	return &rpcpb.SlgMapRedirectTroopAnswer{Ok: true, PayloadRaw: troopBriefBytes}, nil
}

/*
功能: HandleSpeedupMapTroop 缩短指定行军或返城部队的剩余行程耗时并刷新光轨
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleSpeedupMapTroop(
	slgMapActor *mapactor.SlgMapActor,
	slgMapSpeedupTroopAsk *rpcpb.SlgMapSpeedupTroopAsk,
) (*rpcpb.SlgMapSpeedupTroopAnswer, error) {
	// 1. 校验部队归属并按加速比例提升移动速度与缩短剩余抵达时间
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := mapState.TroopMap[slgMapSpeedupTroopAsk.GetTroopId()]
	if troop == nil || troop.OwnerPlayerID != slgMapSpeedupTroopAsk.GetPlayerId() {
		return &rpcpb.SlgMapSpeedupTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
	}
	ratioPct := slgMapSpeedupTroopAsk.GetRatioPct()
	if ratioPct <= 0 || ratioPct >= 90 {
		ratioPct = 30
	}
	factor := 100.0 / float64(100-ratioPct)
	troop.MoveSpeedTilesPerSec *= factor
	nowMillis := clock.NowMillis()
	if troop.ArriveTimeMs > nowMillis {
		remainMillis := float64(troop.ArriveTimeMs - nowMillis)
		troop.ArriveTimeMs = nowMillis + int64(math.Max(200, remainMillis/factor))
	}
	// 2. 标记部队脏态、同步刷新光轨与 AOI 视图并返回最新部队简报
	mapState.DirtyTroopIDs[troop.TroopID] = true
	slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, false)
	cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)
	troopBriefBytes, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop))
	return &rpcpb.SlgMapSpeedupTroopAnswer{Ok: true, PayloadRaw: troopBriefBytes}, nil
}

/*
功能: HandleRecallMapTroop 召回单支行军、采集、扎营或参战中的部队返回主城（兼容驰援集结主动撤军与集结发车/解散召回）
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleRecallMapTroop(
	slgMapActor *mapactor.SlgMapActor,
	slgMapRecallTroopAsk *rpcpb.SlgMapRecallTroopAsk,
) (*rpcpb.SlgMapRecallTroopAnswer, error) {
	// 1. 校验部队归属；若已在返城中则幂等直接返回；若为驰援交接态且非集结侧召回则拒绝防并发竞态
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := mapState.TroopMap[slgMapRecallTroopAsk.GetTroopId()]
	if troop == nil || troop.OwnerPlayerID != slgMapRecallTroopAsk.GetPlayerId() {
		return &rpcpb.SlgMapRecallTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
	}
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING) {
		troopBriefBytes, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop))
		return &rpcpb.SlgMapRecallTroopAnswer{Ok: true, PayloadRaw: troopBriefBytes}, nil
	}
	if troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN) {
		if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED) && !slgMapRecallTroopAsk.GetFromRally() {
			return &rpcpb.SlgMapRecallTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
		}
		if !slgMapRecallTroopAsk.GetFromRally() && troop.RallyID > 0 {
			_ = actor.PostProto(
				rallyactor.SlgRallyActorID{RallyID: troop.RallyID},
				&rpcpb.SlgRallyLeaveAsk{
					PlayerId: troop.OwnerPlayerID,
					TroopId:  troop.TroopID,
				},
			)
		}
	}
	if battleID := mapState.TroopBattleID[troop.TroopID]; battleID > 0 {
		_ = actor.PostProto(
			battleactor.SlgBattleActorID{BattleID: battleID},
			&rpcpb.SlgBattleRetreatAsk{UnitEntityId: troop.TroopID},
		)
	}
	// 2. 采集中则先结算已采资源，再统一切换为返城行军并返回最新部队简报
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) && troop.TargetObjID > 0 {
		slgMapMarchManager.finishGatherAndReturn(mapState, troop, mapState.ObjMap[troop.TargetObjID])
	} else {
		slgMapMarchManager.startReturnHome(mapState, troop)
	}
	troopBriefBytes, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop))
	return &rpcpb.SlgMapRecallTroopAnswer{Ok: true, PayloadRaw: troopBriefBytes}, nil
}

/*
功能: HandleConsumeMapRallyTroop 集结房间确认驰援部队抵达队长主城后，原子摘除大地图上的驰援行军实体与光轨
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleConsumeMapRallyTroop(
	slgMapActor *mapactor.SlgMapActor,
	slgMapConsumeRallyTroopAsk *rpcpb.SlgMapConsumeRallyTroopAsk,
) (*rpcpb.SlgMapConsumeRallyTroopAnswer, error) {
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := mapState.TroopMap[slgMapConsumeRallyTroopAsk.GetTroopId()]
	if troop == nil {
		return &rpcpb.SlgMapConsumeRallyTroopAnswer{Ok: true}, nil
	}
	slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, true)
	slgMapMarchManager.slgMapManager.RemoveTroopFromState(mapState, troop.TroopID, true)
	return &rpcpb.SlgMapConsumeRallyTroopAnswer{Ok: true}, nil
}

/*
功能: HandleRecallAllMapPlayerTroops 迁服/KvK 返乡强制瞬归指定玩家全部在外部队
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleRecallAllMapPlayerTroops(
	slgMapActor *mapactor.SlgMapActor,
	slgMapRecallAllOfPlayerAsk *rpcpb.SlgMapRecallAllOfPlayerAsk,
) (*rpcpb.SlgMapRecallAllOfPlayerAnswer, error) {
	// 1. 收集指定玩家在当前大地图上的全部在外部队 ID 列表
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troopIDs := make([]int64, 0)
	for troopID, troop := range mapState.TroopMap {
		if troop.OwnerPlayerID == slgMapRecallAllOfPlayerAsk.GetPlayerId() {
			troopIDs = append(troopIDs, troopID)
		}
	}
	// 2. 逐支脱战、摘除大地图索引与光轨并异步回写兵力与奖励归城入账
	for _, troopID := range troopIDs {
		troop := mapState.TroopMap[troopID]
		if troop == nil {
			continue
		}
		if battleID := mapState.TroopBattleID[troopID]; battleID > 0 {
			_ = actor.PostProto(
				battleactor.SlgBattleActorID{BattleID: battleID},
				&rpcpb.SlgBattleRetreatAsk{UnitEntityId: troopID},
			)
		}
		if len(troop.RallyContributors) > 1 {
			slgMapMarchManager.splitRallyTroopReturnHome(mapState, troop)
		}
		slgMapMarchManager.slgMapManager.RemoveTroopFromState(mapState, troopID, true)
		slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, true)
		slgMapMarchManager.postPlayerActorMarchReturn(troop)
	}
	return &rpcpb.SlgMapRecallAllOfPlayerAnswer{Ok: true}, nil
}

/*
功能: HandleBroadcastMapBattleFrame 将独立 SlgBattleActor 产出的 1Hz 战斗帧广播给战场周边九宫格在线观察者
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleBroadcastMapBattleFrame(
	slgMapActor *mapactor.SlgMapActor,
	slgMapBroadcastBattleAsk *rpcpb.SlgMapBroadcastBattleAsk,
) (*rpcpb.SlgMapBroadcastBattleAnswer, error) {
	// 1. 反序列化实时战斗帧并收集战场中心九宫格内的在线观察者与参战双方玩家
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	var battleFramePush clientpb.SlgBattleFramePush
	if proto.Unmarshal(slgMapBroadcastBattleAsk.GetFrameRaw(), &battleFramePush) != nil || slgMapMarchManager.playerService == nil {
		return &rpcpb.SlgMapBroadcastBattleAnswer{Ok: true}, nil
	}
	watchers := slgMapMarchManager.slgMapManager.CollectNineGridWatchers(mapState, battleFramePush.GetCenterX(), battleFramePush.GetCenterY())
	for _, battleUnit := range battleFramePush.GetUnits() {
		if battleUnit.GetOwnerPlayerId() > 0 {
			watchers[battleUnit.GetOwnerPlayerId()] = true
		}
	}
	// 2. 向去重后的观察者集合原样转发战斗帧字节载荷
	for playerID := range watchers {
		slgMapMarchManager.playerService.PostPlayerActorPushRaw(playerID, int32(clientpb.MsgId_SLG_BATTLE_FRAME_PUSH), slgMapBroadcastBattleAsk.GetFrameRaw())
	}
	return &rpcpb.SlgMapBroadcastBattleAnswer{Ok: true}, nil
}

/*
功能: HandleSettleMapBattleResult 接收 SlgBattleActor 战毕回写，原子结算实体伤亡/摧毁/占领/城防归零打飞与全员返城
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleSettleMapBattleResult(
	slgMapActor *mapactor.SlgMapActor,
	slgMapBattleFinishedAsk *rpcpb.SlgMapBattleFinishedAsk,
) (*rpcpb.SlgMapBattleFinishedAnswer, error) {
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	var battleFinishResult battlemgr.BattleFinishResult
	if json.Unmarshal(slgMapBattleFinishedAsk.GetResultJson(), &battleFinishResult) != nil {
		return &rpcpb.SlgMapBattleFinishedAnswer{Ok: false}, nil
	}
	slgMapMarchManager.settleBattleResult(mapState, &battleFinishResult)
	return &rpcpb.SlgMapBattleFinishedAnswer{Ok: true}, nil
}

/*
功能: HandleTickMapTroops 2Hz（500ms）推进全图所有行军与采集部队，并在 30s 周期执行时间片生态补刷与脏盘落库
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleTickMapTroops(
	slgMapActor *mapactor.SlgMapActor,
	slgMapTickAsk *rpcpb.SlgMapTickAsk,
) (*rpcpb.SlgMapTickAnswer, error) {
	mapState := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	nowMillis := slgMapTickAsk.GetNowMs()
	if nowMillis <= 0 {
		nowMillis = clock.NowMillis()
	}

	// 1. 遍历全图所有在外部队推进 2Hz 坐标与采集进度
	troopIDs := make([]int64, 0, len(mapState.TroopMap))
	for troopID := range mapState.TroopMap {
		troopIDs = append(troopIDs, troopID)
	}
	for _, troopID := range troopIDs {
		troop := mapState.TroopMap[troopID]
		if troop == nil {
			continue
		}
		slgMapMarchManager.advanceTroop(mapState, troop, nowMillis)
	}

	// 2. 逢 30s 落盘节拍：按时间片轮巡补刷 1 个生态区野外配额，并将所有脏实体与脏部队写库
	if slgMapTickAsk.GetFlushDb() {
		sliceIndex := mapState.ReplenishSlice % (model.DefaultRegionGrid * model.DefaultRegionGrid)
		mapState.ReplenishSlice++
		slgMapMarchManager.slgMapManager.SeedWildObjectsInZone(mapState, sliceIndex/model.DefaultRegionGrid, sliceIndex%model.DefaultRegionGrid)
		slgMapMarchManager.slgMapManager.FlushDirtyToMongo(mapState)
	}
	return &rpcpb.SlgMapTickAnswer{Ok: true}, nil
}

/*
功能: advanceTroop 按时间步长推进单支部队采集或沿折线移动（全图单一真相源，零跨块边界！）
*/
func (slgMapMarchManager *SlgMapMarchManager) advanceTroop(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop, nowMillis int64) {
	deltaSec := float64(nowMillis-troop.LastTickMs) / 1000.0
	if deltaSec <= 0 {
		troop.LastTickMs = nowMillis
		return
	}
	troop.LastTickMs = nowMillis

	// 1. 采集中：按采集速率累计资源，采满负重或矿点枯竭则自动返城
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) {
		targetObj := mapState.ObjMap[troop.TargetObjID]
		if targetObj == nil || targetObj.RemainResource <= 0 {
			slgMapMarchManager.finishGatherAndReturn(mapState, troop, targetObj)
			return
		}
		ratePerSec := float64(troop.GatherRatePerMin) / 60.0
		if ratePerSec < 5 {
			ratePerSec = 15
		}
		gain := int64(math.Round(ratePerSec * deltaSec))
		if gain <= 0 {
			gain = 1
		}
		space := troop.LoadCap - troop.CarriedAmount
		if gain > space {
			gain = space
		}
		if gain > targetObj.RemainResource {
			gain = targetObj.RemainResource
		}
		troop.CarriedAmount += gain
		targetObj.RemainResource -= gain
		mapState.DirtyTroopIDs[troop.TroopID] = true
		mapState.DirtyObjIDs[targetObj.ObjID] = true
		if troop.CarriedAmount >= troop.LoadCap || targetObj.RemainResource <= 0 {
			slgMapMarchManager.finishGatherAndReturn(mapState, troop, targetObj)
		}
		return
	}

	// 2. 仅行军中 / 返程中推进位置并刷新纯内存 30×30 AOI 桶归属
	if troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING) &&
		troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING) {
		return
	}
	oldCellX, oldCellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	isReturning := troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
	targetFootprint := int32(1)
	if !isReturning && troop.TargetObjID > 0 {
		if targetObj := mapState.ObjMap[troop.TargetObjID]; targetObj != nil && targetObj.Footprint > 0 {
			targetFootprint = targetObj.Footprint
		}
	}
	stopDistX100 := maputil.ResolveMarchStopDistX100(troop.MarchType, troop.AttackRangeX100, targetFootprint, isReturning)
	moveDistX100 := troop.MoveSpeedTilesPerSec * deltaSec * 100.0
	arrived := slgMapMarchManager.moveAlongWaypointsWithStop(troop, moveDistX100, stopDistX100)
	mapState.DirtyTroopIDs[troop.TroopID] = true

	newCellX, newCellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	if oldCellX != newCellX || oldCellY != newCellY {
		delete(mapState.AoiCells[oldCellX][oldCellY].TroopIDs, troop.TroopID)
		mapState.AoiCells[newCellX][newCellY].TroopIDs[troop.TroopID] = true
	}
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, newCellX, newCellY, troop)

	// 3. 抵达目标点：返城直接入账，其余直接在本 Actor 内权威分派 14 种到达行为
	if arrived {
		if isReturning {
			slgMapMarchManager.slgMapManager.RemoveTroopFromState(mapState, troop.TroopID, true)
			slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, true)
			slgMapMarchManager.postPlayerActorMarchReturn(troop)
			return
		}
		slgMapMarchManager.onTroopArrived(mapState, troop)
	}
}

/*
功能: moveAlongWaypointsWithStop 按固定步长沿路径点折线推进部队，并在距目标中心 stopDistX100 外缘精准停靠（杜绝与目标重叠）
*/
func (slgMapMarchManager *SlgMapMarchManager) moveAlongWaypointsWithStop(troop *db.DbSlgTroop, remainDistX100 float64, stopDistX100 float64) bool {
	// 1. 校验航点非空，若起点已处于目标停靠外缘距离内则直接判定抵达
	if len(troop.Waypoints) == 0 {
		return true
	}
	lastWaypoint := troop.Waypoints[len(troop.Waypoints)-1]
	finalX := float64(lastWaypoint.X * 100)
	finalY := float64(lastWaypoint.Y * 100)
	currentX := float64(troop.CurX100)
	currentY := float64(troop.CurY100)

	if stopDistX100 > 0 && math.Hypot(finalX-currentX, finalY-currentY) <= stopDistX100 {
		return true
	}
	// 2. 沿折线航点逐步消耗剩余行军步长，若进入目标停靠半径则投影回外缘精准停靠
	for remainDistX100 > 0 {
		nextIndex := int(troop.WaypointIdx) + 1
		if nextIndex >= len(troop.Waypoints) {
			if stopDistX100 <= 0 {
				troop.CurX100 = lastWaypoint.X * 100
				troop.CurY100 = lastWaypoint.Y * 100
			}
			return true
		}
		nextX := float64(troop.Waypoints[nextIndex].X * 100)
		nextY := float64(troop.Waypoints[nextIndex].Y * 100)
		prevX := currentX
		prevY := currentY
		deltaX := nextX - currentX
		deltaY := nextY - currentY
		segmentLen := math.Hypot(deltaX, deltaY)
		if segmentLen <= remainDistX100 || segmentLen < 1.0 {
			currentX = nextX
			currentY = nextY
			troop.WaypointIdx = int32(nextIndex)
			remainDistX100 -= segmentLen
		} else {
			ratio := remainDistX100 / segmentLen
			currentX += deltaX * ratio
			currentY += deltaY * ratio
			remainDistX100 = 0
		}
		if stopDistX100 > 0 {
			if math.Hypot(finalX-currentX, finalY-currentY) <= stopDistX100 {
				dirX := prevX - finalX
				dirY := prevY - finalY
				dirLen := math.Hypot(dirX, dirY)
				if dirLen > 1.0 {
					currentX = finalX + (dirX/dirLen)*stopDistX100
					currentY = finalY + (dirY/dirLen)*stopDistX100
				}
				troop.CurX100 = int32(math.Round(currentX))
				troop.CurY100 = int32(math.Round(currentY))
				return true
			}
		}
	}
	// 3. 回写部队最新百倍坐标并返回是否已到达终点或停靠外缘
	troop.CurX100 = int32(math.Round(currentX))
	troop.CurY100 = int32(math.Round(currentY))
	if stopDistX100 > 0 && math.Hypot(finalX-currentX, finalY-currentY) <= stopDistX100 {
		return true
	}
	return int(troop.WaypointIdx) >= len(troop.Waypoints)-1
}

/*
功能: onTroopArrived 在单 SlgMapActor 内权威分派全部 14 种 SLG 行军到达行为
*/
func (slgMapMarchManager *SlgMapMarchManager) onTroopArrived(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 移除已抵达部队的行军光轨并读取行军指令类型
	slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, true)
	marchType := clientpb.SlgMarchType(troop.MarchType)

	// 2. 按行军类型权威分派扎营、侦查、采集、开战、驻防、建旗、商队贸易或遗迹探索行为
	switch marchType {
	case clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP:
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_CAMPING)
		cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
		slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)

	case clientpb.SlgMarchType_SLG_MARCH_SCOUT:
		targetObj := mapState.ObjMap[troop.TargetObjID]
		if targetObj != nil && maputil.IsSameSideObj(troop, targetObj) {
			slgMapMarchManager.startReturnHome(mapState, troop)
			return
		}
		intel := map[string]any{
			"type":       "scout",
			"x":          troop.TargetX,
			"y":          troop.TargetY,
			"targetX":    troop.TargetX,
			"targetY":    troop.TargetY,
			"name":       "未知坐标",
			"targetName": "未知坐标",
		}
		if targetObj != nil {
			intel["name"] = targetObj.Name
			intel["targetName"] = targetObj.Name
			intel["level"] = targetObj.Level
			intel["ownerName"] = targetObj.OwnerName
			intel["allianceTag"] = targetObj.AllianceTag
			intel["power"] = targetObj.Power
			intel["garrison"] = targetObj.MonsterTroops
			intel["garrisonTroops"] = targetObj.MonsterTroops
			intel["wallHp"] = targetObj.WallHP
			intel["remainResource"] = targetObj.RemainResource
		}
		intelJSON, _ := json.Marshal(intel)
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     troop.OwnerPlayerID,
			ReceiverServer: mapState.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_SCOUT),
			Title:          fmt.Sprintf("斥候侦查报告 (%d,%d)", troop.TargetX, troop.TargetY),
			Content:        fmt.Sprintf("斥候已完成对 (%d,%d) 的情报侦查，详情见战报卡片。", troop.TargetX, troop.TargetY),
			ReportJson:     string(intelJSON),
		})
		slgMapMarchManager.startReturnHome(mapState, troop)

	case clientpb.SlgMarchType_SLG_MARCH_GATHER_RESOURCE:
		targetObj := mapState.ObjMap[troop.TargetObjID]
		if targetObj == nil || targetObj.RemainResource <= 0 {
			slgMapMarchManager.startReturnHome(mapState, troop)
			return
		}
		if occupierTroopID := mapState.ObjGatherTroop[targetObj.ObjID]; occupierTroopID > 0 && occupierTroopID != troop.TroopID {
			if occupierTroop := mapState.TroopMap[occupierTroopID]; occupierTroop != nil && !maputil.IsSameSide(troop, occupierTroop) {
				slgMapMarchManager.launchTroopVsTroopBattle(mapState, troop, occupierTroop, "pvp_field", targetObj.ObjID)
				return
			}
		}
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING)
		troop.CarriedResourceItemID = targetObj.ResourceItemID
		baseRate := targetObj.BaseGatherRatePerMin
		if baseRate <= 0 {
			baseRate = 950
		}
		troop.GatherRatePerMin = int32(math.Round(float64(baseRate) * (1.0 + float64(troop.AttrSnapshot.GatherSpeedBps)/10000.0)))
		mapState.ObjGatherTroop[targetObj.ObjID] = troop.TroopID
		cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
		slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_START:
		targetObj := mapState.ObjMap[troop.TargetObjID]
		if targetObj == nil || maputil.IsSameSideObj(troop, targetObj) {
			slgMapMarchManager.startReturnHome(mapState, troop)
			return
		}
		battleKind := "pve"
		if maputil.IsCityObjType(targetObj.ObjType) {
			battleKind = "city_siege"
		} else if maputil.IsCapturableBuildingObjType(targetObj.ObjType) {
			battleKind = "building_siege"
		}
		slgMapMarchManager.launchTroopVsObjBattle(mapState, troop, targetObj, battleKind)

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY:
		targetObj := mapState.ObjMap[troop.TargetObjID]
		if targetObj == nil || targetObj.CrossShadow || targetObj.ShieldEndMs > clock.NowMillis() || maputil.IsSameSideObj(troop, targetObj) {
			slgMapMarchManager.startReturnHome(mapState, troop)
			return
		}
		slgMapMarchManager.launchTroopVsObjBattle(mapState, troop, targetObj, "city_siege")

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_BUILDING:
		targetObj := mapState.ObjMap[troop.TargetObjID]
		if targetObj == nil || maputil.IsSameSideObj(troop, targetObj) {
			slgMapMarchManager.startReturnHome(mapState, troop)
			return
		}
		slgMapMarchManager.launchTroopVsObjBattle(mapState, troop, targetObj, "building_siege")

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_INTERCEPT:
		targetTroop := mapState.TroopMap[troop.TargetTroopID]
		if targetTroop == nil || maputil.IsSameSide(troop, targetTroop) {
			slgMapMarchManager.startReturnHome(mapState, troop)
			return
		}
		slgMapMarchManager.launchTroopVsTroopBattle(mapState, troop, targetTroop, "pvp_field", 0)

	case clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN:
		// 驰援部队抵达队长主城：先置为入城交接态并异步通知 SlgRallyActor 确认抵达；若房间已关闭则立即原路返城（零吞兵、零翻倍）
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED)
		mapState.DirtyTroopIDs[troop.TroopID] = true
		arriveErr := actor.PostProto(
			rallyactor.SlgRallyActorID{RallyID: troop.RallyID},
			&rpcpb.SlgRallyArriveAsk{
				PlayerId: troop.OwnerPlayerID,
				TroopId:  troop.TroopID,
			},
		)
		if arriveErr != nil {
			slgMapMarchManager.startReturnHome(mapState, troop)
		}

	case clientpb.SlgMarchType_SLG_MARCH_REINFORCE_GARRISON:
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED)
		cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
		slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)

	case clientpb.SlgMarchType_SLG_MARCH_BUILD_TERRITORY:
		if targetObj := mapState.ObjMap[troop.TargetObjID]; targetObj != nil && maputil.IsAllianceTerritoryObjType(targetObj.ObjType) {
			targetObj.BuildProgressPermille = maputil.BuildCompletePermille
			mapState.DirtyObjIDs[targetObj.ObjID] = true
			cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(targetObj.X, targetObj.Y)
			slgMapMarchManager.slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, targetObj)
		}
		slgMapMarchManager.startReturnHome(mapState, troop)

	case clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE:
		if targetObj := mapState.ObjMap[troop.TargetObjID]; targetObj != nil && targetObj.OwnerPlayerID > 0 && len(troop.TradeResMap) > 0 {
			delivered := make(map[int32]int64, len(troop.TradeResMap))
			for itemID, amount := range troop.TradeResMap {
				if amount > 0 {
					delivered[itemID] = amount * maputil.AllianceTradeTaxRatePct / 100
				}
			}
			_ = actor.PostProto(
				playeractor.PlayerActorID{PlayerID: targetObj.OwnerPlayerID},
				&rpcpb.PlayerMarchReturnAsk{RewardItems: delivered},
			)
			troop.TradeResMap = nil
		}
		slgMapMarchManager.startReturnHome(mapState, troop)

	case clientpb.SlgMarchType_SLG_MARCH_EXPLORE_DISCOVERY:
		if targetObj := mapState.ObjMap[troop.TargetObjID]; targetObj != nil {
			if troop.RewardItems == nil {
				troop.RewardItems = make(map[int32]int64)
			}
			troop.RewardItems[1001] += 15000
			troop.RewardItems[1004] += 5000
			troop.RewardItems[50001] += 2
			troop.HeroExpGain += 200
			slgMapMarchManager.slgMapManager.RemoveObjFromState(mapState, targetObj.ObjID)
			rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
				ReceiverId:     troop.OwnerPlayerID,
				ReceiverServer: mapState.ServerID,
				Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_GATHER),
				Title:          "远古遗迹奇遇探索收获",
				Content:        "部队探索遗迹发现丰厚宝藏：粮食 +15000、金币 +5000、5分钟加速卡 ×2！",
			})
		}
		slgMapMarchManager.startReturnHome(mapState, troop)

	case clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE:
		if targetObj := mapState.ObjMap[troop.TargetObjID]; targetObj != nil {
			slgMapMarchManager.launchTroopVsObjBattle(mapState, troop, targetObj, "pve")
		} else {
			slgMapMarchManager.slgMapManager.RemoveTroopFromState(mapState, troop.TroopID, true)
		}

	default:
		slgMapMarchManager.startReturnHome(mapState, troop)
	}
}

/*
功能: finishGatherAndReturn 结算矿点采集收获并切换部队为满载返城状态
*/
func (slgMapMarchManager *SlgMapMarchManager) finishGatherAndReturn(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop, targetObj *db.DbSlgMapObj) {
	// 1. 释放矿点采集占位，若资源已采空则同步摘除该矿点实体
	if targetObj != nil {
		if mapState.ObjGatherTroop[targetObj.ObjID] == troop.TroopID {
			delete(mapState.ObjGatherTroop, targetObj.ObjID)
		}
		if targetObj.RemainResource <= 0 {
			slgMapMarchManager.slgMapManager.RemoveObjFromState(mapState, targetObj.ObjID)
		}
	}
	// 2. 将携带采集资源转入返城奖励清单、投递采集报告邮件并出发返城
	if troop.CarriedResourceItemID > 0 && troop.CarriedAmount > 0 {
		if troop.RewardItems == nil {
			troop.RewardItems = make(map[int32]int64)
		}
		troop.RewardItems[troop.CarriedResourceItemID] += troop.CarriedAmount
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     troop.OwnerPlayerID,
			ReceiverServer: mapState.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_GATHER),
			Title:          "资源采集完成报告",
			Content:        fmt.Sprintf("部队圆满完成野外采集，满载资源 %d 单位返回主城！", troop.CarriedAmount),
		})
	}
	slgMapMarchManager.startReturnHome(mapState, troop)
}

/*
功能: startReturnHome 将部队切换为返城行军状态并自动对齐玩家最新主城坐标（支持主城迁城/打飞后自动改道回新家，集结大军自动分兵各回各家）
*/
func (slgMapMarchManager *SlgMapMarchManager) startReturnHome(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 若为多成员联盟集结大军返城，先在战场按出兵占比分兵：各参战盟友生成独立返城部队奔回各自城池，队长保留自身份额
	if len(troop.RallyContributors) > 1 && troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING) {
		slgMapMarchManager.splitRallyTroopReturnHome(mapState, troop)
	}
	// 2. 消除原目标主城的敌袭告警，并同步对齐玩家最新主城坐标（兼容迁城/打飞）
	slgMapMarchManager.slgMapManager.ClearTroopAttackWarning(mapState, troop)

	if cityObj := mapState.ObjMap[mapState.Player2CityObjID[troop.OwnerPlayerID]]; cityObj != nil {
		troop.HomeCityX = cityObj.X
		troop.HomeCityY = cityObj.Y
	}
	// 2. 规划返城 A* 路径、重置部队返程状态与抵达时间，并刷新光轨与 AOI 广播
	terrainMap := model.SharedTerrainMap()
	startX, startY := troop.CurX100/100, troop.CurY100/100
	waypoints := model.FindPath(terrainMap, startX, startY, troop.HomeCityX, troop.HomeCityY, troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT))
	nowMillis := clock.NowMillis()
	speed := troop.MoveSpeedTilesPerSec
	if speed < 2.0 {
		speed = 3.0
	}
	pathDist := model.PathLengthTiles(waypoints)
	troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
	troop.TargetX = troop.HomeCityX
	troop.TargetY = troop.HomeCityY
	troop.TargetObjID = 0
	troop.TargetTroopID = 0
	troop.Waypoints = waypoints
	troop.WaypointIdx = 0
	troop.DepartTimeMs = nowMillis
	troop.ArriveTimeMs = nowMillis + int64(math.Max(400, pathDist/speed*1000))
	troop.LastTickMs = nowMillis
	mapState.DirtyTroopIDs[troop.TroopID] = true
	slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, false)
	cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(startX, startY)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)
}

/*
功能: replanTroopPath 重新规划自由行军部队的 A* 折线路径与预计抵达时间
*/
func (slgMapMarchManager *SlgMapMarchManager) replanTroopPath(
	mapState *mapactor.SlgMapActorState,
	troop *db.DbSlgTroop,
	marchType int32,
	targetX, targetY int32,
	targetObjID, targetTroopID int64,
) {
	// 1. 从当前实时位置执行 A* 寻路并结合目标占地与射程计算有效行军距离
	terrainMap := model.SharedTerrainMap()
	startX, startY := troop.CurX100/100, troop.CurY100/100
	waypoints := model.FindPath(terrainMap, startX, startY, targetX, targetY, false)
	nowMillis := clock.NowMillis()
	speed := troop.MoveSpeedTilesPerSec
	if speed < 2.0 {
		speed = 2.5
	}
	pathDist := model.PathLengthTiles(waypoints)
	targetFootprint := int32(1)
	if targetObjID > 0 {
		if targetObj := mapState.ObjMap[targetObjID]; targetObj != nil && targetObj.Footprint > 0 {
			targetFootprint = targetObj.Footprint
		}
	}
	stopDistTiles := maputil.ResolveMarchStopDistX100(marchType, troop.AttackRangeX100, targetFootprint, false) / 100.0
	effectiveDist := math.Max(0.3, pathDist-stopDistTiles)
	// 2. 更新部队行军目标、航点与预计抵达时间，并刷新光轨与 AOI 广播
	troop.MarchType = marchType
	troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING)
	troop.TargetX = targetX
	troop.TargetY = targetY
	troop.TargetObjID = targetObjID
	troop.TargetTroopID = targetTroopID
	troop.Waypoints = waypoints
	troop.WaypointIdx = 0
	troop.DepartTimeMs = nowMillis
	troop.ArriveTimeMs = nowMillis + int64(math.Max(400, effectiveDist/speed*1000))
	troop.LastTickMs = nowMillis
	mapState.DirtyTroopIDs[troop.TroopID] = true
	slgMapMarchManager.slgMapManager.SyncMarchLine(mapState, troop, false)
	cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(startX, startY)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)
}

/*
功能: troopToBattleParticipant 将大地图部队实体转换为独立 SlgBattleActor 所需的参战单位快照
*/
func (slgMapMarchManager *SlgMapMarchManager) troopToBattleParticipant(troop *db.DbSlgTroop, side int32) *battlemodel.BattleParticipant {
	// 1. 提取主将英雄 ID 并汇总当前在战总兵力
	var leadHero int32
	if len(troop.HeroIDs) > 0 {
		leadHero = troop.HeroIDs[0]
	}
	totalTroops := maputil.SumUnits(troop.Units)
	// 2. 深拷贝英雄与兵种表并组装实时战局参战单位快照
	return &battlemodel.BattleParticipant{
		UnitEntityID:    troop.TroopID,
		Side:            side,
		OwnerPlayerID:   troop.OwnerPlayerID,
		Name:            troop.OwnerName,
		AllianceID:      troop.AllianceID,
		HomeSectorID:    troop.HomeSectorID,
		LeadHeroID:      leadHero,
		HeroIDs:         append([]int32(nil), troop.HeroIDs...),
		UnitClass:       troop.PrimaryUnitClass,
		BodyRadiusX100:  maputil.TroopBodyRadiusX100,
		AttackRangeX100: troop.AttackRangeX100,
		MoveSpeedTiles:  troop.MoveSpeedTilesPerSec,
		X100:            troop.CurX100,
		Y100:            troop.CurY100,
		InitialUnits:    maputil.CloneInt32Map(troop.Units),
		CurrentTroops:   totalTroops,
		MaxTroops:       totalTroops,
		Attr:            troop.AttrSnapshot,
	}
}

/*
功能: launchTroopVsObjBattle 为行军部队与静态地图实体（野怪/城池/据点）创建或动态增援独立实时战局
*/
func (slgMapMarchManager *SlgMapMarchManager) launchTroopVsObjBattle(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop, targetObj *db.DbSlgMapObj, battleKind string) {
	// 1. 切换部队为交战态并广播，若目标实体已有进行中战局则直接异步增援入团
	troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)

	if existingBattleID := mapState.ObjBattleID[targetObj.ObjID]; existingBattleID > 0 {
		mapState.TroopBattleID[troop.TroopID] = existingBattleID
		slgMapMarchManager.slgBattleService.PostSlgBattleActorReinforce(existingBattleID, slgMapMarchManager.troopToBattleParticipant(troop, 1))
		return
	}

	// 2. 分配新战局 ID、绑定双方索引并构造守方实体（野怪/城池/据点）参战快照
	battleID, _ := slgMapMarchManager.idService.NextBattleID()
	mapState.ObjBattleID[targetObj.ObjID] = battleID
	mapState.TroopBattleID[troop.TroopID] = battleID

	defenderTroops := targetObj.MonsterTroops
	if defenderTroops <= 0 {
		defenderTroops = maputil.DefaultDefendTroops
	}
	rewardExp := maputil.DefaultMonsterRewardExp
	var rewardItemID int32
	var rewardItemCount int64
	if mapObjConfig := config.Tables().TbSlgMapObjConfig.Get(targetObj.ConfigID); mapObjConfig != nil {
		rewardExp = mapObjConfig.RewardExp
		rewardItemID = mapObjConfig.RewardItemId
		rewardItemCount = int64(mapObjConfig.RewardItemCount)
	}
	leashRadiusX100 := int32(0)
	if maputil.IsMonsterObjType(targetObj.ObjType) {
		leashRadiusX100 = maputil.MonsterLeashRadiusX100
	}
	defenderParticipant := &battlemodel.BattleParticipant{
		UnitEntityID:    targetObj.ObjID,
		IsStaticObj:     true,
		Side:            maputil.BattleSideDefender,
		OwnerPlayerID:   targetObj.OwnerPlayerID,
		Name:            targetObj.Name,
		AllianceID:      targetObj.AllianceID,
		HomeSectorID:    targetObj.HomeSectorID,
		UnitClass:       maputil.DefaultDefendUnitClass,
		BodyRadiusX100:  maputil.ObjBodyRadiusX100(targetObj.Footprint),
		AttackRangeX100: maputil.DefaultDefendAttackRange,
		MoveSpeedTiles:  1.4,
		X100:            targetObj.X * 100,
		Y100:            targetObj.Y * 100,
		HomeX100:        targetObj.X * 100,
		HomeY100:        targetObj.Y * 100,
		LeashRadiusX100: leashRadiusX100,
		InitialUnits:    map[int32]int32{maputil.DefaultDefendUnitID: defenderTroops},
		CurrentTroops:   defenderTroops,
		MaxTroops:       defenderTroops,
		Attr: world.SlgBattleAttrSnapshot{
			Atk: int64(maputil.Max32(maputil.DefaultDefendMinAttr, targetObj.MonsterAtk)),
			Def: int64(maputil.Max32(maputil.DefaultDefendMinAttr, targetObj.MonsterDef)),
			HP:  maputil.DefaultDefendUnitHP,
		},
		RewardExp:       rewardExp,
		RewardItemID:    rewardItemID,
		RewardItemCount: rewardItemCount,
	}

	// 3. 异步拉起独立 SlgBattleActor 开启 1Hz 实时战斗
	slgMapMarchManager.slgBattleService.PostSlgBattleActorCreate(battlemgr.BattleCreatePayload{
		BattleID:     battleID,
		ServerID:     mapState.ServerID,
		BattleKind:   battleKind,
		TargetObjID:  targetObj.ObjID,
		CenterX:      targetObj.X,
		CenterY:      targetObj.Y,
		Participants: []*battlemodel.BattleParticipant{slgMapMarchManager.troopToBattleParticipant(troop, maputil.BattleSideAttacker), defenderParticipant},
	})
}

/*
功能: launchTroopVsTroopBattle 为两支敌对野外部队创建或并入实时野外团战
*/
func (slgMapMarchManager *SlgMapMarchManager) launchTroopVsTroopBattle(mapState *mapactor.SlgMapActorState, attackerTroop, defenderTroop *db.DbSlgTroop, battleKind string, objID int64) {
	// 1. 置双方部队为交战态，若守方已在战局中则直接将攻方异步增援入团
	attackerTroop.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	defenderTroop.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	if existingBattleID := mapState.TroopBattleID[defenderTroop.TroopID]; existingBattleID > 0 {
		mapState.TroopBattleID[attackerTroop.TroopID] = existingBattleID
		slgMapMarchManager.slgBattleService.PostSlgBattleActorReinforce(existingBattleID, slgMapMarchManager.troopToBattleParticipant(attackerTroop, maputil.BattleSideAttacker))
		return
	}
	// 2. 分配新战局 ID、登记部队与关联矿点战局索引并异步拉起实时野外团战
	battleID, _ := slgMapMarchManager.idService.NextBattleID()
	mapState.TroopBattleID[attackerTroop.TroopID] = battleID
	mapState.TroopBattleID[defenderTroop.TroopID] = battleID
	if objID > 0 {
		mapState.ObjBattleID[objID] = battleID
	}
	slgMapMarchManager.slgBattleService.PostSlgBattleActorCreate(battlemgr.BattleCreatePayload{
		BattleID:    battleID,
		ServerID:    mapState.ServerID,
		BattleKind:  battleKind,
		TargetObjID: objID,
		CenterX:     defenderTroop.CurX100 / 100,
		CenterY:     defenderTroop.CurY100 / 100,
		Participants: []*battlemodel.BattleParticipant{
			slgMapMarchManager.troopToBattleParticipant(attackerTroop, maputil.BattleSideAttacker),
			slgMapMarchManager.troopToBattleParticipant(defenderTroop, maputil.BattleSideDefender),
		},
	})
}

/*
功能: settleBattleResult 原子结算战毕结果：野怪击杀销毁、据点易主、主城扣防/燃烧/城防归零强制随机打飞及参战部队返城
*/
func (slgMapMarchManager *SlgMapMarchManager) settleBattleResult(mapState *mapactor.SlgMapActorState, battleFinishResult *battlemgr.BattleFinishResult) {
	if battleFinishResult.TargetObjID > 0 && mapState.ObjBattleID[battleFinishResult.TargetObjID] == battleFinishResult.BattleID {
		delete(mapState.ObjBattleID, battleFinishResult.TargetObjID)
	}
	targetObj := mapState.ObjMap[battleFinishResult.TargetObjID]

	// 1. 结算静态目标归属、销毁或主城攻破打飞
	if targetObj != nil {
		if battleFinishResult.WinnerSide == maputil.BattleSideAttacker {
			switch {
			case maputil.IsMonsterObjType(targetObj.ObjType):
				slgMapMarchManager.slgMapManager.RemoveObjFromState(mapState, targetObj.ObjID)
			case maputil.IsCityObjType(targetObj.ObjType):
				targetObj.WallHP -= maputil.CitySiegeWallDamage
				if targetObj.WallHP < 0 {
					targetObj.WallHP = 0
				}
				wallBroken := targetObj.WallHP == 0
				targetObj.BurnEndMs = clock.NowMillis() + maputil.CitySiegeBurnDurationMs
				mapState.DirtyObjIDs[targetObj.ObjID] = true
				if targetObj.OwnerPlayerID > 0 {
					lootRequest := map[int32]int64{
						maputil.ResourceItemFood:  maputil.SiegeLootFood,
						maputil.ResourceItemWood:  maputil.SiegeLootWood,
						maputil.ResourceItemStone: maputil.SiegeLootStone,
						maputil.ResourceItemGold:  maputil.SiegeLootGold,
					}
					if playerCityAttackedAnswer, err := actor.CallProto[*rpcpb.PlayerCityAttackedAnswer](
						playeractor.PlayerActorID{PlayerID: targetObj.OwnerPlayerID},
						&rpcpb.PlayerCityAttackedAsk{
							WallDamage:  maputil.CitySiegeWallDamage,
							BurnEndMs:   targetObj.BurnEndMs,
							LootRequest: lootRequest,
							WallBroken:  wallBroken,
						},
					); err == nil && playerCityAttackedAnswer != nil {
						for _, settledUnit := range battleFinishResult.Units {
							if settledUnit.Side == maputil.BattleSideAttacker && !settledUnit.IsStaticObj {
								if attackerTroop := mapState.TroopMap[settledUnit.UnitEntityID]; attackerTroop != nil {
									if attackerTroop.RewardItems == nil {
										attackerTroop.RewardItems = make(map[int32]int64)
									}
									for itemID, lootAmount := range playerCityAttackedAnswer.GetActualLoot() {
										attackerTroop.RewardItems[itemID] += lootAmount
									}
									break
								}
							}
						}
					}
				}
				if wallBroken {
					// 城防耐久归零：单 Actor 内原子强制随机打飞（旧坐标立刻广播 ObjLeave 消失，新坐标满城防熄火落位）
					slgMapMarchManager.slgMapManager.ForceFlyAwayBrokenCity(mapState, targetObj)
				} else {
					cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(targetObj.X, targetObj.Y)
					slgMapMarchManager.slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, targetObj)
				}
			case maputil.IsCapturableBuildingObjType(targetObj.ObjType):
				for _, settledUnit := range battleFinishResult.Units {
					if settledUnit.Side == maputil.BattleSideAttacker && !settledUnit.IsStaticObj {
						if attackerTroop := mapState.TroopMap[settledUnit.UnitEntityID]; attackerTroop != nil {
							targetObj.OwnerPlayerID = attackerTroop.OwnerPlayerID
							targetObj.OwnerName = attackerTroop.OwnerName
							targetObj.AllianceID = attackerTroop.AllianceID
							targetObj.AllianceTag = attackerTroop.AllianceTag
							targetObj.AllianceName = attackerTroop.AllianceTag
							targetObj.HomeSectorID = attackerTroop.HomeSectorID
							targetObj.OccupyStartMs = clock.NowMillis()
							targetObj.MonsterTroops = targetObj.MonsterMaxTroops
							mapState.DirtyObjIDs[targetObj.ObjID] = true
							cellX, cellY := slgMapMarchManager.slgMapManager.aoiCellOf(targetObj.X, targetObj.Y)
							slgMapMarchManager.slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, targetObj)
							break
						}
					}
				}
			}
		} else {
			for _, settledUnit := range battleFinishResult.Units {
				if settledUnit.IsStaticObj && settledUnit.UnitEntityID == targetObj.ObjID {
					targetObj.MonsterTroops = settledUnit.RemainTroops
					mapState.DirtyObjIDs[targetObj.ObjID] = true
				}
			}
		}
	}

	// 2. 回写全部参战部队伤亡与奖励并统一出发返城
	for _, settledUnit := range battleFinishResult.Units {
		if settledUnit.IsStaticObj {
			continue
		}
		delete(mapState.TroopBattleID, settledUnit.UnitEntityID)
		troop := mapState.TroopMap[settledUnit.UnitEntityID]
		if troop == nil {
			continue
		}
		troop.Units = settledUnit.SurvivedUnits
		if troop.WoundedUnits == nil {
			troop.WoundedUnits = make(map[int32]int32)
		}
		for unitID, woundedCount := range settledUnit.WoundedUnits {
			troop.WoundedUnits[unitID] += woundedCount
		}
		troop.HeroExpGain += settledUnit.HeroExpGain
		troop.KillsGain += settledUnit.KillsGain
		if battleFinishResult.WinnerSide == settledUnit.Side && battleFinishResult.RewardItemID > 0 && battleFinishResult.RewardItemCount > 0 {
			if troop.RewardItems == nil {
				troop.RewardItems = make(map[int32]int64)
			}
			troop.RewardItems[battleFinishResult.RewardItemID] += battleFinishResult.RewardItemCount
		}
		slgMapMarchManager.startReturnHome(mapState, troop)
	}
}

/*
功能: postPlayerActorMarchReturn 将归城部队兵力、重伤兵与携带战利品异步投递至所属 PlayerActor
*/
func (slgMapMarchManager *SlgMapMarchManager) postPlayerActorMarchReturn(troop *db.DbSlgTroop) {
	// 1. 过滤系统野怪部队并按 KvK 模式换算击杀积分收益
	if troop.OwnerPlayerID <= 0 {
		return
	}
	var kvkScore int64
	if slgMapMarchManager.appConfig != nil && slgMapMarchManager.appConfig.Node.IsKvkMode() && troop.KillsGain > 0 {
		kvkScore = troop.KillsGain * 10
	}
	// 2. 异步单向投递归城入账消息至所属 PlayerActor 邮箱
	_ = actor.PostProto(
		playeractor.PlayerActorID{PlayerID: troop.OwnerPlayerID},
		&rpcpb.PlayerMarchReturnAsk{
			TroopId:        troop.TroopID,
			HeroIds:        troop.HeroIDs,
			SurvivedTroops: troop.Units,
			WoundedTroops:  troop.WoundedUnits,
			RewardItems:    troop.RewardItems,
			HeroExpGain:    troop.HeroExpGain,
			KillsGain:      troop.KillsGain,
			KvkScoreGain:   kvkScore,
		},
	)
}

/*
功能: splitUnitsByContributors 按各参战成员各兵种原始出兵占比无损拆分存活兵或重伤兵（余数归属首位出该兵种成员，确保零舍入吞兵）
*/
func splitUnitsByContributors(totalUnits map[int32]int32, contributors []world.SlgRallyContributor) []map[int32]int32 {
	result := make([]map[int32]int32, len(contributors))
	for idx := range result {
		result[idx] = make(map[int32]int32)
	}
	for unitID, totalCount := range totalUnits {
		if totalCount <= 0 {
			continue
		}
		var initialSum int64
		firstHolderIdx := -1
		for idx, contributor := range contributors {
			contribCount := int64(contributor.InitialUnits[unitID])
			if contribCount > 0 {
				if firstHolderIdx < 0 {
					firstHolderIdx = idx
				}
				initialSum += contribCount
			}
		}
		if initialSum <= 0 || firstHolderIdx < 0 {
			result[0][unitID] += totalCount
			continue
		}
		var assigned int32
		for idx, contributor := range contributors {
			contribCount := int64(contributor.InitialUnits[unitID])
			if contribCount <= 0 {
				continue
			}
			share := int32(int64(totalCount) * contribCount / initialSum)
			if share > 0 {
				result[idx][unitID] = share
				assigned += share
			}
		}
		if remainder := totalCount - assigned; remainder > 0 {
			result[firstHolderIdx][unitID] += remainder
		}
	}
	return result
}

/*
功能: splitRallyTroopReturnHome 集结大军战毕或撤军时按占比拆分兵力/重伤/战功/战利品，为所有参战盟友生成独立返城行军部队
*/
func (slgMapMarchManager *SlgMapMarchManager) splitRallyTroopReturnHome(mapState *mapactor.SlgMapActorState, rallyTroop *db.DbSlgTroop) {
	// 1. 按各兵种原始投入比例拆分存活兵与重伤兵，按总兵力占比拆分击杀战功
	contributors := rallyTroop.RallyContributors
	rallyTroop.RallyContributors = nil
	if len(contributors) <= 1 {
		return
	}
	survivedShares := splitUnitsByContributors(rallyTroop.Units, contributors)
	woundedShares := splitUnitsByContributors(rallyTroop.WoundedUnits, contributors)

	var totalInitialTroops int64
	contributorTotals := make([]int64, len(contributors))
	for idx, contributor := range contributors {
		sum := int64(maputil.SumUnits(contributor.InitialUnits))
		contributorTotals[idx] = sum
		totalInitialTroops += sum
	}
	totalKills := rallyTroop.KillsGain
	totalRewards := rallyTroop.RewardItems
	heroExpGain := rallyTroop.HeroExpGain

	// 2. 更新队长份额，并为每位参战盟友在战场原地派生独立返城部队奔回各自城池
	var assignedKills int64
	for idx, contributor := range contributors {
		var shareKills int64
		if totalKills > 0 && totalInitialTroops > 0 {
			shareKills = totalKills * contributorTotals[idx] / totalInitialTroops
			assignedKills += shareKills
		}
		if contributor.PlayerID == rallyTroop.OwnerPlayerID {
			rallyTroop.OwnerName = contributor.Nickname
			rallyTroop.Units = survivedShares[idx]
			rallyTroop.WoundedUnits = woundedShares[idx]
			rallyTroop.InitialUnits = maputil.CloneInt32Map(contributor.InitialUnits)
			rallyTroop.KillsGain = shareKills
			continue
		}
		allyTroopID := contributor.TroopID
		if allyTroopID <= 0 || mapState.TroopMap[allyTroopID] != nil {
			allyTroopID, _ = slgMapMarchManager.idService.NextTroopID()
		}
		if allyTroopID <= 0 {
			continue
		}
		allyRewards := make(map[int32]int64, len(totalRewards))
		for itemID, amount := range totalRewards {
			if amount > 0 {
				allyRewards[itemID] = amount
			}
		}
		primaryClass, rangeX100, baseSpeed, baseLoad := maputil.LookupUnitStats(contributor.InitialUnits)
		moveSpeed := rallyTroop.MoveSpeedTilesPerSec
		if moveSpeed < baseSpeed {
			moveSpeed = baseSpeed
		}
		allyTroop := &db.DbSlgTroop{
			TroopID:              allyTroopID,
			OwnerPlayerID:        contributor.PlayerID,
			OwnerName:            contributor.Nickname,
			AllianceID:           rallyTroop.AllianceID,
			AllianceTag:          rallyTroop.AllianceTag,
			HomeSectorID:         rallyTroop.HomeSectorID,
			HomeCityX:            contributor.HomeCityX,
			HomeCityY:            contributor.HomeCityY,
			MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN),
			State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
			PrimaryUnitClass:     primaryClass,
			HeroIDs:              append([]int32(nil), contributor.HeroIDs...),
			Units:                survivedShares[idx],
			InitialUnits:         maputil.CloneInt32Map(contributor.InitialUnits),
			WoundedUnits:         woundedShares[idx],
			CurX100:              rallyTroop.CurX100,
			CurY100:              rallyTroop.CurY100,
			RallyID:              rallyTroop.RallyID,
			AttackRangeX100:      rangeX100,
			MoveSpeedTilesPerSec: moveSpeed,
			LoadCap:              baseLoad,
			RewardItems:          allyRewards,
			HeroExpGain:          heroExpGain,
			KillsGain:            shareKills,
		}
		slgMapMarchManager.slgMapManager.AddTroopToState(mapState, allyTroop, true)
		slgMapMarchManager.startReturnHome(mapState, allyTroop)
	}
	if remainderKills := totalKills - assignedKills; remainderKills > 0 {
		rallyTroop.KillsGain += remainderKills
	}
}

/*
功能: BuildTroopForRallyLaunch 从联盟集结发车载荷构建大军部队文档
*/
func BuildTroopForRallyLaunch(rallyLaunchPayload rallymgr.RallyLaunchPayload, troopID int64) *db.DbSlgTroop {
	// 1. 规划队长主城至集结目标的 A* 路径并结合兵种表计算行军速度、射程与起始区块
	terrainMap := model.SharedTerrainMap()
	waypoints := model.FindPath(terrainMap, rallyLaunchPayload.StartX, rallyLaunchPayload.StartY, rallyLaunchPayload.TargetX, rallyLaunchPayload.TargetY, false)
	nowMillis := clock.NowMillis()
	primaryClass, rangeX100, baseSpeed, baseLoad := maputil.LookupUnitStats(rallyLaunchPayload.MergedUnits)
	speed := baseSpeed * (1.0 + float64(rallyLaunchPayload.AttrSnapshot.MarchSpeedBps)/10000.0)
	if speed < 2.2 {
		speed = 2.4
	}
	pathDist := model.PathLengthTiles(waypoints)
	regionX, regionY := terrainMap.RegionOf(rallyLaunchPayload.StartX, rallyLaunchPayload.StartY)
	// 2. 封装集结大军兵力、参战成员出兵清单、英雄、负重与属性快照返回大地图部队文档
	return &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        rallyLaunchPayload.LeaderPlayerID,
		OwnerName:            fmt.Sprintf("[%s]%s(集结大军)", rallyLaunchPayload.AllianceTag, rallyLaunchPayload.LeaderName),
		AllianceID:           rallyLaunchPayload.AllianceID,
		AllianceTag:          rallyLaunchPayload.AllianceTag,
		HomeSectorID:         rallyLaunchPayload.HomeSectorID,
		HomeCityX:            rallyLaunchPayload.StartX,
		HomeCityY:            rallyLaunchPayload.StartY,
		RegionX:              regionX,
		RegionY:              regionY,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_START),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     primaryClass,
		HeroIDs:              rallyLaunchPayload.HeroIDs,
		Units:                maputil.CloneInt32Map(rallyLaunchPayload.MergedUnits),
		InitialUnits:         maputil.CloneInt32Map(rallyLaunchPayload.MergedUnits),
		CurX100:              rallyLaunchPayload.StartX * 100,
		CurY100:              rallyLaunchPayload.StartY * 100,
		TargetX:              rallyLaunchPayload.TargetX,
		TargetY:              rallyLaunchPayload.TargetY,
		TargetObjID:          rallyLaunchPayload.TargetObjID,
		TargetTroopID:        rallyLaunchPayload.TargetTroopID,
		RallyID:              rallyLaunchPayload.RallyID,
		AttackRangeX100:      rangeX100,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            waypoints,
		DepartTimeMs:         nowMillis,
		ArriveTimeMs:         nowMillis + int64(math.Max(1000, pathDist/speed*1000)),
		LastTickMs:           nowMillis,
		LoadCap:              baseLoad,
		AttrSnapshot:         rallyLaunchPayload.AttrSnapshot,
		RallyContributors:    rallyLaunchPayload.Contributors,
	}
}
