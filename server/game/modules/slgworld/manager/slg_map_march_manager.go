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
	ask *rpcpb.SlgMapSpawnTroopAsk,
) (*rpcpb.SlgMapSpawnTroopAnswer, error) {
	// 1. 解析部队快照并在落位前权威校验同盟友军保护（禁止攻击/侦查自己或同联盟目标）
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	var troop db.DbSlgTroop
	if err := json.Unmarshal(ask.GetTroopJson(), &troop); err != nil {
		return &rpcpb.SlgMapSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	if maputil.IsHostileMarchType(troop.MarchType) {
		if troop.TargetObjID > 0 {
			if targetObj := state.ObjMap[troop.TargetObjID]; targetObj != nil && maputil.IsSameSideObj(&troop, targetObj) {
				return &rpcpb.SlgMapSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
			}
		}
		if troop.TargetTroopID > 0 {
			if targetTroop := state.TroopMap[troop.TargetTroopID]; targetTroop != nil && maputil.IsSameSide(&troop, targetTroop) {
				return &rpcpb.SlgMapSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
			}
		}
	}
	slgMapMarchManager.slgMapManager.AddTroopToState(state, &troop, true)

	// 2. 光栅化同步行军光轨、广播部队出现并触发攻城敌袭红光告警
	slgMapMarchManager.slgMapManager.SyncMarchLine(state, &troop, false)
	cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, &troop)
	slgMapMarchManager.tryPushAttackWarning(state, &troop)

	raw, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(state, &troop))
	return &rpcpb.SlgMapSpawnTroopAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: tryPushAttackWarning 当部队以敌对姿态攻击玩家主城时向守方推送红光告警
*/
func (slgMapMarchManager *SlgMapMarchManager) tryPushAttackWarning(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 过滤非攻城敌袭类行军并校验目标为其他玩家的合法主城
	if troop.TargetObjID <= 0 || slgMapMarchManager.playerService == nil {
		return
	}
	mType := clientpb.SlgMarchType(troop.MarchType)
	if mType != clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY &&
		mType != clientpb.SlgMarchType_SLG_MARCH_RALLY_START &&
		mType != clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE {
		return
	}
	targetObj := state.ObjMap[troop.TargetObjID]
	if targetObj == nil || !maputil.IsCityObjType(targetObj.ObjType) || targetObj.OwnerPlayerID <= 0 || targetObj.OwnerPlayerID == troop.OwnerPlayerID {
		return
	}
	// 2. 向守方在线玩家推送敌袭红光告警及预计到达时间
	slgMapMarchManager.playerService.PushProtoToPlayer(targetObj.OwnerPlayerID, clientpb.MsgId_SLG_ATTACK_WARN_PUSH, &clientpb.SlgAttackWarnPush{
		ServerId:        state.ServerID,
		AttackerTroopId: troop.TroopID,
		AttackerName:    troop.OwnerName,
		MarchType:       int32(mType),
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
	ask *rpcpb.SlgMapRedirectTroopAsk,
) (*rpcpb.SlgMapRedirectTroopAnswer, error) {
	// 1. 校验部队存在且归属请求玩家
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := state.TroopMap[ask.GetTroopId()]
	if troop == nil || troop.OwnerPlayerID != ask.GetPlayerId() {
		return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
	}

	// 2. 若部队正在实时战斗中，直接将走位或切换锁定目标指令异步转发给 SlgBattleActor
	if battleID := state.TroopBattleID[troop.TroopID]; battleID > 0 {
		_ = actor.PostProto(
			battleactor.SlgBattleActorID{BattleID: battleID},
			&rpcpb.SlgBattleRedirectAsk{
				UnitEntityId:  troop.TroopID,
				TargetTroopId: ask.GetTargetTroopId(),
				MoveX100:      ask.GetTargetX() * 100,
				MoveY100:      ask.GetTargetY() * 100,
			},
		)
		raw, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(state, troop))
		return &rpcpb.SlgMapRedirectTroopAnswer{Ok: true, PayloadRaw: raw}, nil
	}

	// 3. 非战斗状态：清理采集占位并重新规划 A* 路线
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) && troop.TargetObjID > 0 {
		if state.ObjGatherTroop[troop.TargetObjID] == troop.TroopID {
			delete(state.ObjGatherTroop, troop.TargetObjID)
		}
	}
	targetX := ask.GetTargetX()
	targetY := ask.GetTargetY()
	marchType := int32(clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP)
	if ask.GetTargetTroopId() > 0 {
		if enemy := state.TroopMap[ask.GetTargetTroopId()]; enemy != nil {
			if maputil.IsSameSide(troop, enemy) {
				return &rpcpb.SlgMapRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY)}, nil
			}
			targetX = enemy.CurX100 / 100
			targetY = enemy.CurY100 / 100
		}
		marchType = int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP)
	} else if ask.GetTargetObjId() > 0 {
		if targetObj := state.ObjMap[ask.GetTargetObjId()]; targetObj != nil {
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
	slgMapMarchManager.slgMapManager.ClearTroopAttackWarning(state, troop)
	slgMapMarchManager.replanTroopPath(state, troop, marchType, targetX, targetY, ask.GetTargetObjId(), ask.GetTargetTroopId())
	slgMapMarchManager.tryPushAttackWarning(state, troop)
	raw, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(state, troop))
	return &rpcpb.SlgMapRedirectTroopAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleSpeedupMapTroop 缩短指定行军或返城部队的剩余行程耗时并刷新光轨
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleSpeedupMapTroop(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapSpeedupTroopAsk,
) (*rpcpb.SlgMapSpeedupTroopAnswer, error) {
	// 1. 校验部队归属并按加速比例提升移动速度与缩短剩余抵达时间
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := state.TroopMap[ask.GetTroopId()]
	if troop == nil || troop.OwnerPlayerID != ask.GetPlayerId() {
		return &rpcpb.SlgMapSpeedupTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
	}
	ratioPct := ask.GetRatioPct()
	if ratioPct <= 0 || ratioPct >= 90 {
		ratioPct = 30
	}
	factor := 100.0 / float64(100-ratioPct)
	troop.MoveSpeedTilesPerSec *= factor
	nowMs := clock.NowMillis()
	if troop.ArriveTimeMs > nowMs {
		remain := float64(troop.ArriveTimeMs - nowMs)
		troop.ArriveTimeMs = nowMs + int64(math.Max(200, remain/factor))
	}
	// 2. 标记部队脏态、同步刷新光轨与 AOI 视图并返回最新部队简报
	state.DirtyTroopIDs[troop.TroopID] = true
	slgMapMarchManager.slgMapManager.SyncMarchLine(state, troop, false)
	cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)
	raw, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(state, troop))
	return &rpcpb.SlgMapSpeedupTroopAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleRecallMapTroop 召回单支行军、采集、扎营或参战中的部队返回主城
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleRecallMapTroop(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapRecallTroopAsk,
) (*rpcpb.SlgMapRecallTroopAnswer, error) {
	// 1. 校验部队归属，若正处于实时战局则先异步通知 SlgBattleActor 脱战撤军
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troop := state.TroopMap[ask.GetTroopId()]
	if troop == nil || troop.OwnerPlayerID != ask.GetPlayerId() {
		return &rpcpb.SlgMapRecallTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
	}
	if battleID := state.TroopBattleID[troop.TroopID]; battleID > 0 {
		_ = actor.PostProto(
			battleactor.SlgBattleActorID{BattleID: battleID},
			&rpcpb.SlgBattleRetreatAsk{UnitEntityId: troop.TroopID},
		)
	}
	// 2. 采集中则先结算已采资源，再统一切换为返城行军并返回最新部队简报
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) && troop.TargetObjID > 0 {
		slgMapMarchManager.finishGatherAndReturn(state, troop, state.ObjMap[troop.TargetObjID])
	} else {
		slgMapMarchManager.startReturnHome(state, troop)
	}
	raw, _ := proto.Marshal(slgMapMarchManager.slgMapProtoManager.ToTroopBriefProto(state, troop))
	return &rpcpb.SlgMapRecallTroopAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleRecallAllMapPlayerTroops 迁服/KvK 返乡强制瞬归指定玩家全部在外部队
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleRecallAllMapPlayerTroops(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapRecallAllOfPlayerAsk,
) (*rpcpb.SlgMapRecallAllOfPlayerAnswer, error) {
	// 1. 收集指定玩家在当前大地图上的全部在外部队 ID 列表
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	troopIDs := make([]int64, 0)
	for troopID, troop := range state.TroopMap {
		if troop.OwnerPlayerID == ask.GetPlayerId() {
			troopIDs = append(troopIDs, troopID)
		}
	}
	// 2. 逐支脱战、摘除大地图索引与光轨并异步回写兵力与奖励归城入账
	for _, troopID := range troopIDs {
		troop := state.TroopMap[troopID]
		if troop == nil {
			continue
		}
		if battleID := state.TroopBattleID[troopID]; battleID > 0 {
			_ = actor.PostProto(
				battleactor.SlgBattleActorID{BattleID: battleID},
				&rpcpb.SlgBattleRetreatAsk{UnitEntityId: troopID},
			)
		}
		slgMapMarchManager.slgMapManager.RemoveTroopFromState(state, troopID, true)
		slgMapMarchManager.slgMapManager.SyncMarchLine(state, troop, true)
		slgMapMarchManager.creditTroopBackHome(troop)
	}
	return &rpcpb.SlgMapRecallAllOfPlayerAnswer{Ok: true}, nil
}

/*
功能: HandleBroadcastMapBattleFrame 将独立 SlgBattleActor 产出的 1Hz 战斗帧广播给战场周边九宫格在线观察者
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleBroadcastMapBattleFrame(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapBroadcastBattleAsk,
) (*rpcpb.SlgMapBroadcastBattleAnswer, error) {
	// 1. 反序列化实时战斗帧并收集战场中心九宫格内的在线观察者与参战双方玩家
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	var frame clientpb.SlgBattleFramePush
	if proto.Unmarshal(ask.GetFrameRaw(), &frame) != nil || slgMapMarchManager.playerService == nil {
		return &rpcpb.SlgMapBroadcastBattleAnswer{Ok: true}, nil
	}
	watchers := slgMapMarchManager.slgMapManager.CollectNineGridWatchers(state, frame.GetCenterX(), frame.GetCenterY())
	for _, u := range frame.GetUnits() {
		if u.GetOwnerPlayerId() > 0 {
			watchers[u.GetOwnerPlayerId()] = true
		}
	}
	// 2. 向去重后的观察者集合原样转发战斗帧字节载荷
	for playerID := range watchers {
		slgMapMarchManager.playerService.PushRawToPlayer(playerID, int32(clientpb.MsgId_SLG_BATTLE_FRAME_PUSH), ask.GetFrameRaw())
	}
	return &rpcpb.SlgMapBroadcastBattleAnswer{Ok: true}, nil
}

/*
功能: HandleSettleMapBattleResult 接收 SlgBattleActor 战毕回写，原子结算实体伤亡/摧毁/占领/城防归零打飞与全员返城
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleSettleMapBattleResult(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapBattleFinishedAsk,
) (*rpcpb.SlgMapBattleFinishedAnswer, error) {
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	var res battlemgr.BattleFinishResult
	if json.Unmarshal(ask.GetResultJson(), &res) != nil {
		return &rpcpb.SlgMapBattleFinishedAnswer{Ok: false}, nil
	}
	slgMapMarchManager.settleBattleResult(state, &res)
	return &rpcpb.SlgMapBattleFinishedAnswer{Ok: true}, nil
}

/*
功能: HandleTickMapTroops 2Hz（500ms）推进全图所有行军与采集部队，并在 30s 周期执行时间片生态补刷与脏盘落库
*/
func (slgMapMarchManager *SlgMapMarchManager) HandleTickMapTroops(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapTickAsk,
) (*rpcpb.SlgMapTickAnswer, error) {
	state := slgMapMarchManager.slgMapManager.ensureMapInitialized(slgMapActor)
	nowMs := ask.GetNowMs()
	if nowMs <= 0 {
		nowMs = clock.NowMillis()
	}

	// 1. 遍历全图所有在外部队推进 2Hz 坐标与采集进度
	troopIDs := make([]int64, 0, len(state.TroopMap))
	for troopID := range state.TroopMap {
		troopIDs = append(troopIDs, troopID)
	}
	for _, troopID := range troopIDs {
		troop := state.TroopMap[troopID]
		if troop == nil {
			continue
		}
		slgMapMarchManager.advanceTroop(state, troop, nowMs)
	}

	// 2. 逢 30s 落盘节拍：按时间片轮巡补刷 1 个生态区野外配额，并将所有脏实体与脏部队写库
	if ask.GetFlushDb() {
		sliceIdx := state.ReplenishSlice % (model.DefaultRegionGrid * model.DefaultRegionGrid)
		state.ReplenishSlice++
		slgMapMarchManager.slgMapManager.SeedWildObjectsInZone(state, sliceIdx/model.DefaultRegionGrid, sliceIdx%model.DefaultRegionGrid)
		slgMapMarchManager.slgMapManager.FlushDirtyToMongo(state)
	}
	return &rpcpb.SlgMapTickAnswer{Ok: true}, nil
}

/*
功能: advanceTroop 按时间步长推进单支部队采集或沿折线移动（全图单一真相源，零跨块边界！）
*/
func (slgMapMarchManager *SlgMapMarchManager) advanceTroop(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop, nowMs int64) {
	dtSec := float64(nowMs-troop.LastTickMs) / 1000.0
	if dtSec <= 0 {
		troop.LastTickMs = nowMs
		return
	}
	troop.LastTickMs = nowMs

	// 1. 采集中：按采集速率累计资源，采满负重或矿点枯竭则自动返城
	if troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) {
		obj := state.ObjMap[troop.TargetObjID]
		if obj == nil || obj.RemainResource <= 0 {
			slgMapMarchManager.finishGatherAndReturn(state, troop, obj)
			return
		}
		ratePerSec := float64(troop.GatherRatePerMin) / 60.0
		if ratePerSec < 5 {
			ratePerSec = 15
		}
		gain := int64(math.Round(ratePerSec * dtSec))
		if gain <= 0 {
			gain = 1
		}
		space := troop.LoadCap - troop.CarriedAmount
		if gain > space {
			gain = space
		}
		if gain > obj.RemainResource {
			gain = obj.RemainResource
		}
		troop.CarriedAmount += gain
		obj.RemainResource -= gain
		state.DirtyTroopIDs[troop.TroopID] = true
		state.DirtyObjIDs[obj.ObjID] = true
		if troop.CarriedAmount >= troop.LoadCap || obj.RemainResource <= 0 {
			slgMapMarchManager.finishGatherAndReturn(state, troop, obj)
		}
		return
	}

	// 2. 仅行军中 / 返程中推进位置并刷新纯内存 30×30 AOI 桶归属
	if troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING) &&
		troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING) {
		return
	}
	oldCX, oldCY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	isReturning := troop.State == int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
	targetFootprint := int32(1)
	if !isReturning && troop.TargetObjID > 0 {
		if targetObj := state.ObjMap[troop.TargetObjID]; targetObj != nil && targetObj.Footprint > 0 {
			targetFootprint = targetObj.Footprint
		}
	}
	stopDistX100 := maputil.ResolveMarchStopDistX100(troop.MarchType, troop.AttackRangeX100, targetFootprint, isReturning)
	moveDistX100 := troop.MoveSpeedTilesPerSec * dtSec * 100.0
	arrived := slgMapMarchManager.moveAlongWaypointsWithStop(troop, moveDistX100, stopDistX100)
	state.DirtyTroopIDs[troop.TroopID] = true

	newCX, newCY := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	if oldCX != newCX || oldCY != newCY {
		delete(state.AoiCells[oldCX][oldCY].TroopIDs, troop.TroopID)
		state.AoiCells[newCX][newCY].TroopIDs[troop.TroopID] = true
	}
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, newCX, newCY, troop)

	// 3. 抵达目标点：返城直接入账，其余直接在本 Actor 内权威分派 14 种到达行为
	if arrived {
		if isReturning {
			slgMapMarchManager.slgMapManager.RemoveTroopFromState(state, troop.TroopID, true)
			slgMapMarchManager.slgMapManager.SyncMarchLine(state, troop, true)
			slgMapMarchManager.creditTroopBackHome(troop)
			return
		}
		slgMapMarchManager.onTroopArrived(state, troop)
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
	last := troop.Waypoints[len(troop.Waypoints)-1]
	finalX := float64(last.X * 100)
	finalY := float64(last.Y * 100)
	cx := float64(troop.CurX100)
	cy := float64(troop.CurY100)

	if stopDistX100 > 0 && math.Hypot(finalX-cx, finalY-cy) <= stopDistX100 {
		return true
	}
	// 2. 沿折线航点逐步消耗剩余行军步长，若进入目标停靠半径则投影回外缘精准停靠
	for remainDistX100 > 0 {
		nextIdx := int(troop.WaypointIdx) + 1
		if nextIdx >= len(troop.Waypoints) {
			if stopDistX100 <= 0 {
				troop.CurX100 = last.X * 100
				troop.CurY100 = last.Y * 100
			}
			return true
		}
		dstX := float64(troop.Waypoints[nextIdx].X * 100)
		dstY := float64(troop.Waypoints[nextIdx].Y * 100)
		prevX := cx
		prevY := cy
		dx := dstX - cx
		dy := dstY - cy
		segLen := math.Hypot(dx, dy)
		if segLen <= remainDistX100 || segLen < 1.0 {
			cx = dstX
			cy = dstY
			troop.WaypointIdx = int32(nextIdx)
			remainDistX100 -= segLen
		} else {
			ratio := remainDistX100 / segLen
			cx += dx * ratio
			cy += dy * ratio
			remainDistX100 = 0
		}
		if stopDistX100 > 0 {
			if math.Hypot(finalX-cx, finalY-cy) <= stopDistX100 {
				vx := prevX - finalX
				vy := prevY - finalY
				vLen := math.Hypot(vx, vy)
				if vLen > 1.0 {
					cx = finalX + (vx/vLen)*stopDistX100
					cy = finalY + (vy/vLen)*stopDistX100
				}
				troop.CurX100 = int32(math.Round(cx))
				troop.CurY100 = int32(math.Round(cy))
				return true
			}
		}
	}
	// 3. 回写部队最新百倍坐标并返回是否已到达终点或停靠外缘
	troop.CurX100 = int32(math.Round(cx))
	troop.CurY100 = int32(math.Round(cy))
	if stopDistX100 > 0 && math.Hypot(finalX-cx, finalY-cy) <= stopDistX100 {
		return true
	}
	return int(troop.WaypointIdx) >= len(troop.Waypoints)-1
}

/*
功能: onTroopArrived 在单 SlgMapActor 内权威分派全部 14 种 SLG 行军到达行为
*/
func (slgMapMarchManager *SlgMapMarchManager) onTroopArrived(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 移除已抵达部队的行军光轨并读取行军指令类型
	slgMapMarchManager.slgMapManager.SyncMarchLine(state, troop, true)
	mType := clientpb.SlgMarchType(troop.MarchType)

	// 2. 按行军类型权威分派扎营、侦查、采集、开战、驻防、建旗、商队贸易或遗迹探索行为
	switch mType {
	case clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP:
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_CAMPING)
		cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
		slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)

	case clientpb.SlgMarchType_SLG_MARCH_SCOUT:
		obj := state.ObjMap[troop.TargetObjID]
		if obj != nil && maputil.IsSameSideObj(troop, obj) {
			slgMapMarchManager.startReturnHome(state, troop)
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
		if obj != nil {
			intel["name"] = obj.Name
			intel["targetName"] = obj.Name
			intel["level"] = obj.Level
			intel["ownerName"] = obj.OwnerName
			intel["allianceTag"] = obj.AllianceTag
			intel["power"] = obj.Power
			intel["garrison"] = obj.MonsterTroops
			intel["garrisonTroops"] = obj.MonsterTroops
			intel["wallHp"] = obj.WallHP
			intel["remainResource"] = obj.RemainResource
		}
		intelJSON, _ := json.Marshal(intel)
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     troop.OwnerPlayerID,
			ReceiverServer: state.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_SCOUT),
			Title:          fmt.Sprintf("斥候侦查报告 (%d,%d)", troop.TargetX, troop.TargetY),
			Content:        fmt.Sprintf("斥候已完成对 (%d,%d) 的情报侦查，详情见战报卡片。", troop.TargetX, troop.TargetY),
			ReportJson:     string(intelJSON),
		})
		slgMapMarchManager.startReturnHome(state, troop)

	case clientpb.SlgMarchType_SLG_MARCH_GATHER_RESOURCE:
		obj := state.ObjMap[troop.TargetObjID]
		if obj == nil || obj.RemainResource <= 0 {
			slgMapMarchManager.startReturnHome(state, troop)
			return
		}
		if occTroopID := state.ObjGatherTroop[obj.ObjID]; occTroopID > 0 && occTroopID != troop.TroopID {
			if occ := state.TroopMap[occTroopID]; occ != nil && !maputil.IsSameSide(troop, occ) {
				slgMapMarchManager.launchTroopVsTroopBattle(state, troop, occ, "pvp_field", obj.ObjID)
				return
			}
		}
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING)
		troop.CarriedResourceItemID = obj.ResourceItemID
		baseRate := obj.BaseGatherRatePerMin
		if baseRate <= 0 {
			baseRate = 950
		}
		troop.GatherRatePerMin = int32(math.Round(float64(baseRate) * (1.0 + float64(troop.AttrSnapshot.GatherSpeedBps)/10000.0)))
		state.ObjGatherTroop[obj.ObjID] = troop.TroopID
		cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
		slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_START:
		obj := state.ObjMap[troop.TargetObjID]
		if obj == nil || maputil.IsSameSideObj(troop, obj) {
			slgMapMarchManager.startReturnHome(state, troop)
			return
		}
		kind := "pve"
		if maputil.IsCityObjType(obj.ObjType) {
			kind = "city_siege"
		} else if maputil.IsCapturableBuildingObjType(obj.ObjType) {
			kind = "building_siege"
		}
		slgMapMarchManager.launchTroopVsObjBattle(state, troop, obj, kind)

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY:
		obj := state.ObjMap[troop.TargetObjID]
		if obj == nil || obj.CrossShadow || obj.ShieldEndMs > clock.NowMillis() || maputil.IsSameSideObj(troop, obj) {
			slgMapMarchManager.startReturnHome(state, troop)
			return
		}
		slgMapMarchManager.launchTroopVsObjBattle(state, troop, obj, "city_siege")

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_BUILDING:
		obj := state.ObjMap[troop.TargetObjID]
		if obj == nil || maputil.IsSameSideObj(troop, obj) {
			slgMapMarchManager.startReturnHome(state, troop)
			return
		}
		slgMapMarchManager.launchTroopVsObjBattle(state, troop, obj, "building_siege")

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_INTERCEPT:
		targetTroop := state.TroopMap[troop.TargetTroopID]
		if targetTroop == nil || maputil.IsSameSide(troop, targetTroop) {
			slgMapMarchManager.startReturnHome(state, troop)
			return
		}
		slgMapMarchManager.launchTroopVsTroopBattle(state, troop, targetTroop, "pvp_field", 0)

	case clientpb.SlgMarchType_SLG_MARCH_REINFORCE_GARRISON:
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED)
		cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
		slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)

	case clientpb.SlgMarchType_SLG_MARCH_BUILD_TERRITORY:
		if obj := state.ObjMap[troop.TargetObjID]; obj != nil && maputil.IsAllianceTerritoryObjType(obj.ObjType) {
			obj.BuildProgressPermille = maputil.BuildCompletePermille
			state.DirtyObjIDs[obj.ObjID] = true
			cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(obj.X, obj.Y)
			slgMapMarchManager.slgMapManager.BroadcastObjEnter(state, cx, cy, obj)
		}
		slgMapMarchManager.startReturnHome(state, troop)

	case clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE:
		if obj := state.ObjMap[troop.TargetObjID]; obj != nil && obj.OwnerPlayerID > 0 && len(troop.TradeResMap) > 0 {
			delivered := make(map[int32]int64, len(troop.TradeResMap))
			for itemID, amt := range troop.TradeResMap {
				if amt > 0 {
					delivered[itemID] = amt * maputil.AllianceTradeTaxRatePct / 100
				}
			}
			_ = actor.PostProto(
				playeractor.PlayerActorID{PlayerID: obj.OwnerPlayerID},
				&rpcpb.PlayerMarchReturnAsk{RewardItems: delivered},
			)
			troop.TradeResMap = nil
		}
		slgMapMarchManager.startReturnHome(state, troop)

	case clientpb.SlgMarchType_SLG_MARCH_EXPLORE_DISCOVERY:
		if obj := state.ObjMap[troop.TargetObjID]; obj != nil {
			if troop.RewardItems == nil {
				troop.RewardItems = make(map[int32]int64)
			}
			troop.RewardItems[1001] += 15000
			troop.RewardItems[1004] += 5000
			troop.RewardItems[50001] += 2
			troop.HeroExpGain += 200
			slgMapMarchManager.slgMapManager.RemoveObjFromState(state, obj.ObjID)
			rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
				ReceiverId:     troop.OwnerPlayerID,
				ReceiverServer: state.ServerID,
				Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_GATHER),
				Title:          "远古遗迹奇遇探索收获",
				Content:        "部队探索遗迹发现丰厚宝藏：粮食 +15000、金币 +5000、5分钟加速卡 ×2！",
			})
		}
		slgMapMarchManager.startReturnHome(state, troop)

	case clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE:
		if obj := state.ObjMap[troop.TargetObjID]; obj != nil {
			slgMapMarchManager.launchTroopVsObjBattle(state, troop, obj, "pve")
		} else {
			slgMapMarchManager.slgMapManager.RemoveTroopFromState(state, troop.TroopID, true)
		}

	default:
		slgMapMarchManager.startReturnHome(state, troop)
	}
}

/*
功能: finishGatherAndReturn 结算矿点采集收获并切换部队为满载返城状态
*/
func (slgMapMarchManager *SlgMapMarchManager) finishGatherAndReturn(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop, obj *db.DbSlgMapObj) {
	// 1. 释放矿点采集占位，若资源已采空则同步摘除该矿点实体
	if obj != nil {
		if state.ObjGatherTroop[obj.ObjID] == troop.TroopID {
			delete(state.ObjGatherTroop, obj.ObjID)
		}
		if obj.RemainResource <= 0 {
			slgMapMarchManager.slgMapManager.RemoveObjFromState(state, obj.ObjID)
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
			ReceiverServer: state.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_GATHER),
			Title:          "资源采集完成报告",
			Content:        fmt.Sprintf("部队圆满完成野外采集，满载资源 %d 单位返回主城！", troop.CarriedAmount),
		})
	}
	slgMapMarchManager.startReturnHome(state, troop)
}

/*
功能: startReturnHome 将部队切换为返城行军状态并自动对齐玩家最新主城坐标（支持主城迁城/打飞后自动改道回新家）
*/
func (slgMapMarchManager *SlgMapMarchManager) startReturnHome(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 消除原目标主城的敌袭告警，并同步对齐玩家最新主城坐标（兼容迁城/打飞）
	slgMapMarchManager.slgMapManager.ClearTroopAttackWarning(state, troop)

	if cityObj := state.ObjMap[state.Player2CityObjID[troop.OwnerPlayerID]]; cityObj != nil {
		troop.HomeCityX = cityObj.X
		troop.HomeCityY = cityObj.Y
	}
	// 2. 规划返城 A* 路径、重置部队返程状态与抵达时间，并刷新光轨与 AOI 广播
	terrainMap := model.SharedTerrainMap()
	startX, startY := troop.CurX100/100, troop.CurY100/100
	wps := model.FindPath(terrainMap, startX, startY, troop.HomeCityX, troop.HomeCityY, troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT))
	nowMs := clock.NowMillis()
	speed := troop.MoveSpeedTilesPerSec
	if speed < 2.0 {
		speed = 3.0
	}
	dist := model.PathLengthTiles(wps)
	troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
	troop.TargetX = troop.HomeCityX
	troop.TargetY = troop.HomeCityY
	troop.TargetObjID = 0
	troop.TargetTroopID = 0
	troop.Waypoints = wps
	troop.WaypointIdx = 0
	troop.DepartTimeMs = nowMs
	troop.ArriveTimeMs = nowMs + int64(math.Max(400, dist/speed*1000))
	troop.LastTickMs = nowMs
	state.DirtyTroopIDs[troop.TroopID] = true
	slgMapMarchManager.slgMapManager.SyncMarchLine(state, troop, false)
	cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(startX, startY)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)
}

/*
功能: replanTroopPath 重新规划自由行军部队的 A* 折线路径与预计抵达时间
*/
func (slgMapMarchManager *SlgMapMarchManager) replanTroopPath(
	state *mapactor.SlgMapActorState,
	troop *db.DbSlgTroop,
	marchType int32,
	targetX, targetY int32,
	targetObjID, targetTroopID int64,
) {
	// 1. 从当前实时位置执行 A* 寻路并结合目标占地与射程计算有效行军距离
	terrainMap := model.SharedTerrainMap()
	startX, startY := troop.CurX100/100, troop.CurY100/100
	wps := model.FindPath(terrainMap, startX, startY, targetX, targetY, false)
	nowMs := clock.NowMillis()
	speed := troop.MoveSpeedTilesPerSec
	if speed < 2.0 {
		speed = 2.5
	}
	dist := model.PathLengthTiles(wps)
	targetFootprint := int32(1)
	if targetObjID > 0 {
		if targetObj := state.ObjMap[targetObjID]; targetObj != nil && targetObj.Footprint > 0 {
			targetFootprint = targetObj.Footprint
		}
	}
	stopDistTiles := maputil.ResolveMarchStopDistX100(marchType, troop.AttackRangeX100, targetFootprint, false) / 100.0
	effectiveDist := math.Max(0.3, dist-stopDistTiles)
	// 2. 更新部队行军目标、航点与预计抵达时间，并刷新光轨与 AOI 广播
	troop.MarchType = marchType
	troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING)
	troop.TargetX = targetX
	troop.TargetY = targetY
	troop.TargetObjID = targetObjID
	troop.TargetTroopID = targetTroopID
	troop.Waypoints = wps
	troop.WaypointIdx = 0
	troop.DepartTimeMs = nowMs
	troop.ArriveTimeMs = nowMs + int64(math.Max(400, effectiveDist/speed*1000))
	troop.LastTickMs = nowMs
	state.DirtyTroopIDs[troop.TroopID] = true
	slgMapMarchManager.slgMapManager.SyncMarchLine(state, troop, false)
	cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(startX, startY)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)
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
	total := maputil.SumUnits(troop.Units)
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
		CurrentTroops:   total,
		MaxTroops:       total,
		Attr:            troop.AttrSnapshot,
	}
}

/*
功能: launchTroopVsObjBattle 为行军部队与静态地图实体（野怪/城池/据点）创建或动态增援独立实时战局
*/
func (slgMapMarchManager *SlgMapMarchManager) launchTroopVsObjBattle(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop, obj *db.DbSlgMapObj, kind string) {
	// 1. 切换部队为交战态并广播，若目标实体已有进行中战局则直接异步增援入团
	troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	slgMapMarchManager.slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)

	if existingBattleID := state.ObjBattleID[obj.ObjID]; existingBattleID > 0 {
		state.TroopBattleID[troop.TroopID] = existingBattleID
		slgMapMarchManager.slgBattleService.PostReinforceBattle(existingBattleID, slgMapMarchManager.troopToBattleParticipant(troop, 1))
		return
	}

	// 2. 分配新战局 ID、绑定双方索引并构造守方实体（野怪/城池/据点）参战快照
	battleID, _ := slgMapMarchManager.idService.NextBattleID()
	state.ObjBattleID[obj.ObjID] = battleID
	state.TroopBattleID[troop.TroopID] = battleID

	defTroops := obj.MonsterTroops
	if defTroops <= 0 {
		defTroops = maputil.DefaultDefendTroops
	}
	rewardExp := maputil.DefaultMonsterRewardExp
	var rewardItemID int32
	var rewardItemCount int64
	if cfg := config.Tables().TbSlgMapObjConfig.Get(obj.ConfigID); cfg != nil {
		rewardExp = cfg.RewardExp
		rewardItemID = cfg.RewardItemId
		rewardItemCount = int64(cfg.RewardItemCount)
	}
	leash := int32(0)
	if maputil.IsMonsterObjType(obj.ObjType) {
		leash = maputil.MonsterLeashRadiusX100
	}
	defPart := &battlemodel.BattleParticipant{
		UnitEntityID:    obj.ObjID,
		IsStaticObj:     true,
		Side:            maputil.BattleSideDefender,
		OwnerPlayerID:   obj.OwnerPlayerID,
		Name:            obj.Name,
		AllianceID:      obj.AllianceID,
		HomeSectorID:    obj.HomeSectorID,
		UnitClass:       maputil.DefaultDefendUnitClass,
		BodyRadiusX100:  maputil.ObjBodyRadiusX100(obj.Footprint),
		AttackRangeX100: maputil.DefaultDefendAttackRange,
		MoveSpeedTiles:  1.4,
		X100:            obj.X * 100,
		Y100:            obj.Y * 100,
		HomeX100:        obj.X * 100,
		HomeY100:        obj.Y * 100,
		LeashRadiusX100: leash,
		InitialUnits:    map[int32]int32{maputil.DefaultDefendUnitID: defTroops},
		CurrentTroops:   defTroops,
		MaxTroops:       defTroops,
		Attr: world.SlgBattleAttrSnapshot{
			Atk: int64(maputil.Max32(maputil.DefaultDefendMinAttr, obj.MonsterAtk)),
			Def: int64(maputil.Max32(maputil.DefaultDefendMinAttr, obj.MonsterDef)),
			HP:  maputil.DefaultDefendUnitHP,
		},
		RewardExp:       rewardExp,
		RewardItemID:    rewardItemID,
		RewardItemCount: rewardItemCount,
	}

	// 3. 异步拉起独立 SlgBattleActor 开启 1Hz 实时战斗
	slgMapMarchManager.slgBattleService.PostStartBattle(battlemgr.BattleCreatePayload{
		BattleID:     battleID,
		ServerID:     state.ServerID,
		BattleKind:   kind,
		TargetObjID:  obj.ObjID,
		CenterX:      obj.X,
		CenterY:      obj.Y,
		Participants: []*battlemodel.BattleParticipant{slgMapMarchManager.troopToBattleParticipant(troop, maputil.BattleSideAttacker), defPart},
	})
}

/*
功能: launchTroopVsTroopBattle 为两支敌对野外部队创建或并入实时野外团战
*/
func (slgMapMarchManager *SlgMapMarchManager) launchTroopVsTroopBattle(state *mapactor.SlgMapActorState, atkTroop, defTroop *db.DbSlgTroop, kind string, objID int64) {
	// 1. 置双方部队为交战态，若守方已在战局中则直接将攻方异步增援入团
	atkTroop.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	defTroop.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	if existingID := state.TroopBattleID[defTroop.TroopID]; existingID > 0 {
		state.TroopBattleID[atkTroop.TroopID] = existingID
		slgMapMarchManager.slgBattleService.PostReinforceBattle(existingID, slgMapMarchManager.troopToBattleParticipant(atkTroop, maputil.BattleSideAttacker))
		return
	}
	// 2. 分配新战局 ID、登记部队与关联矿点战局索引并异步拉起实时野外团战
	battleID, _ := slgMapMarchManager.idService.NextBattleID()
	state.TroopBattleID[atkTroop.TroopID] = battleID
	state.TroopBattleID[defTroop.TroopID] = battleID
	if objID > 0 {
		state.ObjBattleID[objID] = battleID
	}
	slgMapMarchManager.slgBattleService.PostStartBattle(battlemgr.BattleCreatePayload{
		BattleID:    battleID,
		ServerID:    state.ServerID,
		BattleKind:  kind,
		TargetObjID: objID,
		CenterX:     defTroop.CurX100 / 100,
		CenterY:     defTroop.CurY100 / 100,
		Participants: []*battlemodel.BattleParticipant{
			slgMapMarchManager.troopToBattleParticipant(atkTroop, maputil.BattleSideAttacker),
			slgMapMarchManager.troopToBattleParticipant(defTroop, maputil.BattleSideDefender),
		},
	})
}

/*
功能: settleBattleResult 原子结算战毕结果：野怪击杀销毁、据点易主、主城扣防/燃烧/城防归零强制随机打飞及参战部队返城
*/
func (slgMapMarchManager *SlgMapMarchManager) settleBattleResult(state *mapactor.SlgMapActorState, res *battlemgr.BattleFinishResult) {
	if res.TargetObjID > 0 && state.ObjBattleID[res.TargetObjID] == res.BattleID {
		delete(state.ObjBattleID, res.TargetObjID)
	}
	obj := state.ObjMap[res.TargetObjID]

	// 1. 结算静态目标归属、销毁或主城攻破打飞
	if obj != nil {
		if res.WinnerSide == maputil.BattleSideAttacker {
			switch {
			case maputil.IsMonsterObjType(obj.ObjType):
				slgMapMarchManager.slgMapManager.RemoveObjFromState(state, obj.ObjID)
			case maputil.IsCityObjType(obj.ObjType):
				obj.WallHP -= maputil.CitySiegeWallDamage
				if obj.WallHP < 0 {
					obj.WallHP = 0
				}
				wallBroken := obj.WallHP == 0
				obj.BurnEndMs = clock.NowMillis() + maputil.CitySiegeBurnDurationMs
				state.DirtyObjIDs[obj.ObjID] = true
				if obj.OwnerPlayerID > 0 {
					lootReq := map[int32]int64{
						maputil.ResourceItemFood:  maputil.SiegeLootFood,
						maputil.ResourceItemWood:  maputil.SiegeLootWood,
						maputil.ResourceItemStone: maputil.SiegeLootStone,
						maputil.ResourceItemGold:  maputil.SiegeLootGold,
					}
					if ans, err := actor.CallProto[*rpcpb.PlayerCityAttackedAnswer](
						playeractor.PlayerActorID{PlayerID: obj.OwnerPlayerID},
						&rpcpb.PlayerCityAttackedAsk{
							WallDamage:  maputil.CitySiegeWallDamage,
							BurnEndMs:   obj.BurnEndMs,
							LootRequest: lootReq,
							WallBroken:  wallBroken,
						},
					); err == nil && ans != nil {
						for _, u := range res.Units {
							if u.Side == maputil.BattleSideAttacker && !u.IsStaticObj {
								if tr := state.TroopMap[u.UnitEntityID]; tr != nil {
									if tr.RewardItems == nil {
										tr.RewardItems = make(map[int32]int64)
									}
									for itemID, amt := range ans.GetActualLoot() {
										tr.RewardItems[itemID] += amt
									}
									break
								}
							}
						}
					}
				}
				if wallBroken {
					// 城防耐久归零：单 Actor 内原子强制随机打飞（旧坐标立刻广播 ObjLeave 消失，新坐标满城防熄火落位）
					slgMapMarchManager.slgMapManager.ForceFlyAwayBrokenCity(state, obj)
				} else {
					cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(obj.X, obj.Y)
					slgMapMarchManager.slgMapManager.BroadcastObjEnter(state, cx, cy, obj)
				}
			case maputil.IsCapturableBuildingObjType(obj.ObjType):
				for _, u := range res.Units {
					if u.Side == maputil.BattleSideAttacker && !u.IsStaticObj {
						if tr := state.TroopMap[u.UnitEntityID]; tr != nil {
							obj.OwnerPlayerID = tr.OwnerPlayerID
							obj.OwnerName = tr.OwnerName
							obj.AllianceID = tr.AllianceID
							obj.AllianceTag = tr.AllianceTag
							obj.AllianceName = tr.AllianceTag
							obj.HomeSectorID = tr.HomeSectorID
							obj.OccupyStartMs = clock.NowMillis()
							obj.MonsterTroops = obj.MonsterMaxTroops
							state.DirtyObjIDs[obj.ObjID] = true
							cx, cy := slgMapMarchManager.slgMapManager.aoiCellOf(obj.X, obj.Y)
							slgMapMarchManager.slgMapManager.BroadcastObjEnter(state, cx, cy, obj)
							break
						}
					}
				}
			}
		} else {
			for _, u := range res.Units {
				if u.IsStaticObj && u.UnitEntityID == obj.ObjID {
					obj.MonsterTroops = u.RemainTroops
					state.DirtyObjIDs[obj.ObjID] = true
				}
			}
		}
	}

	// 2. 回写全部参战部队伤亡与奖励并统一出发返城
	for _, u := range res.Units {
		if u.IsStaticObj {
			continue
		}
		delete(state.TroopBattleID, u.UnitEntityID)
		troop := state.TroopMap[u.UnitEntityID]
		if troop == nil {
			continue
		}
		troop.Units = u.SurvivedUnits
		if troop.WoundedUnits == nil {
			troop.WoundedUnits = make(map[int32]int32)
		}
		for uid, cnt := range u.WoundedUnits {
			troop.WoundedUnits[uid] += cnt
		}
		troop.HeroExpGain += u.HeroExpGain
		troop.KillsGain += u.KillsGain
		if res.WinnerSide == u.Side && res.RewardItemID > 0 && res.RewardItemCount > 0 {
			if troop.RewardItems == nil {
				troop.RewardItems = make(map[int32]int64)
			}
			troop.RewardItems[res.RewardItemID] += res.RewardItemCount
		}
		slgMapMarchManager.startReturnHome(state, troop)
	}
}

/*
功能: creditTroopBackHome 将归城部队兵力、重伤兵与携带战利品异步回写至所属 PlayerActor
*/
func (slgMapMarchManager *SlgMapMarchManager) creditTroopBackHome(troop *db.DbSlgTroop) {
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
功能: BuildTroopForRallyLaunch 从联盟集结发车载荷构建大军部队文档
*/
func BuildTroopForRallyLaunch(payload rallymgr.RallyLaunchPayload, troopID int64) *db.DbSlgTroop {
	// 1. 规划队长主城至集结目标的 A* 路径并计算行军时长与起始区块
	terrainMap := model.SharedTerrainMap()
	wps := model.FindPath(terrainMap, payload.StartX, payload.StartY, payload.TargetX, payload.TargetY, false)
	nowMs := clock.NowMillis()
	speed := 2.4
	dist := model.PathLengthTiles(wps)
	rx, ry := terrainMap.RegionOf(payload.StartX, payload.StartY)
	// 2. 封装集结大军兵力、英雄、负重与属性快照返回大地图部队文档
	return &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        payload.LeaderPlayerID,
		OwnerName:            fmt.Sprintf("[%s]%s(集结大军)", payload.AllianceTag, payload.LeaderName),
		AllianceID:           payload.AllianceID,
		AllianceTag:          payload.AllianceTag,
		HomeSectorID:         payload.HomeSectorID,
		HomeCityX:            payload.StartX,
		HomeCityY:            payload.StartY,
		RegionX:              rx,
		RegionY:              ry,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_START),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     1,
		HeroIDs:              payload.HeroIDs,
		Units:                maputil.CloneInt32Map(payload.MergedUnits),
		InitialUnits:         maputil.CloneInt32Map(payload.MergedUnits),
		CurX100:              payload.StartX * 100,
		CurY100:              payload.StartY * 100,
		TargetX:              payload.TargetX,
		TargetY:              payload.TargetY,
		TargetObjID:          payload.TargetObjID,
		TargetTroopID:        payload.TargetTroopID,
		RallyID:              payload.RallyID,
		AttackRangeX100:      150,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            wps,
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + int64(math.Max(1000, dist/speed*1000)),
		LastTickMs:           nowMs,
		LoadCap:              int64(maputil.SumUnits(payload.MergedUnits)) * 20,
		AttrSnapshot:         payload.AttrSnapshot,
	}
}
