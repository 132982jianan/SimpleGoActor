package manager

import (
	"encoding/json"
	"math"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db/world"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
	rallymodel "simplegoactor/server/game/modules/slgrally/model"
	"simplegoactor/server/game/modules/slgrallymgr"
)

/*
集结发车、驰援部队抵达摘除与迟到/解散召回时回调大地图 SlgMapActor 的接口（由 SlgWorldService 自动注入）
*/
type RallyLaunchCallback interface {
	PostSlgMapActorLaunchRallyArmy(launch RallyLaunchPayload)
	PostSlgMapActorRecallTroop(playerID int64, troopID int64)
	PostSlgMapActorConsumeRallyTroop(troopID int64)
}

/*
在 SlgRallyActor 邮箱内串行仲裁集结全生命周期（绝不吞兵、绝不翻倍）
*/
type SlgRallyManager struct {
	rallyLaunchCallback  RallyLaunchCallback             `inject:"optional"` //回调 SlgWorldService 执行大地图发车、驰援摘除与迟到部队召回
	slgRallyMgrService   *slgrallymgr.SlgRallyMgrService `inject:"optional"` //在集结解散、发车或停服时异步通知 SlgRallyMgrActor 清理联盟索引
	slgRallyProtoManager *SlgRallyProtoManager           `inject:""`         //统计集结兵力并组装客户端集结视图 Protobuf
}

/*
功能: postSlgRallyMgrActorUnregister 集结结束时异步通知 SlgRallyMgrActor 清理联盟索引（单向非阻塞防死锁）
*/
func (slgRallyManager *SlgRallyManager) postSlgRallyMgrActorUnregister(allianceID int64, rallyID int64) {
	if slgRallyManager.slgRallyMgrService == nil || allianceID <= 0 || rallyID <= 0 {
		return
	}
	slgRallyManager.slgRallyMgrService.PostSlgRallyMgrActorUnregister(allianceID, rallyID)
}

/*
功能: SetLaunchCallback 注入集结发车与驰援部队协调回调接口
*/
func (slgRallyManager *SlgRallyManager) SetLaunchCallback(rallyLaunchCallback RallyLaunchCallback) {
	slgRallyManager.rallyLaunchCallback = rallyLaunchCallback
}

/*
功能: postPlayerActorRefundMember 已抵达成员在解散或被踢时异步通知 PlayerActor 将兵力、统帅与行军队列安全退还回城
*/
func (slgRallyManager *SlgRallyManager) postPlayerActorRefundMember(member *rallymodel.RallyMember) {
	if !actor.HasDefaultActorManager() || member == nil {
		return
	}
	_ = actor.PostProto(
		playeractor.PlayerActorID{PlayerID: member.PlayerID},
		&rpcpb.PlayerMarchReturnAsk{
			TroopId:        member.TroopID,
			HeroIds:        member.HeroIDs,
			SurvivedTroops: member.Units,
		},
	)
}

/*
功能: releaseOrRefundMember 按兵力归属权安全退兵：已抵达成员由 SlgRallyActor 直退回城，仍在行军中的驰援部队通知 SlgMapActor 掉头返城
*/
func (slgRallyManager *SlgRallyManager) releaseOrRefundMember(member *rallymodel.RallyMember) {
	if member == nil {
		return
	}
	if member.Arrived {
		slgRallyManager.postPlayerActorRefundMember(member)
		return
	}
	if slgRallyManager.rallyLaunchCallback != nil && member.TroopID > 0 {
		slgRallyManager.rallyLaunchCallback.PostSlgMapActorRecallTroop(member.PlayerID, member.TroopID)
	}
}

/*
功能: removePlayerFromMemberOrder 从集结有序成员切片中移除指定玩家 ID
*/
func removePlayerFromMemberOrder(rallyState *rallyactor.SlgRallyActorState, playerID int64) {
	for idx, memberID := range rallyState.MemberOrder {
		if memberID == playerID {
			rallyState.MemberOrder = append(rallyState.MemberOrder[:idx], rallyState.MemberOrder[idx+1:]...)
			return
		}
	}
}

/*
功能: cloneUnitMap 深拷贝兵种数量映射，防止并发共享底层 map
*/
func cloneUnitMap(sourceUnits map[int32]int32) map[int32]int32 {
	clonedUnits := make(map[int32]int32, len(sourceUnits))
	for unitID, count := range sourceUnits {
		if count > 0 {
			clonedUnits[unitID] = count
		}
	}
	return clonedUnits
}

/*
功能: HandleCreateRallyRoom 创建联盟集结房间并锁定队长初始出兵
*/
func (slgRallyManager *SlgRallyManager) HandleCreateRallyRoom(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyCreateAsk *rpcpb.SlgRallyCreateAsk,
) (*rpcpb.SlgRallyCreateAnswer, error) {
	// 1. 校验集结准备时长与容量上限，解析队长战斗属性快照
	rallyState := slgRallyActor.State
	prepareSeconds := slgRallyCreateAsk.GetPrepareSec()
	if prepareSeconds != 30 && prepareSeconds != 60 && prepareSeconds != 180 && prepareSeconds != 300 {
		prepareSeconds = 60
	}
	maxTroops := slgRallyCreateAsk.GetMaxTroops()
	if maxTroops < 10000 {
		maxTroops = 20000
	}
	units := cloneUnitMap(slgRallyCreateAsk.GetUnits())
	var leaderCount int32
	for _, count := range units {
		leaderCount += count
	}
	var attrSnapshot world.SlgBattleAttrSnapshot
	if len(slgRallyCreateAsk.GetAttrSnapshotRaw()) > 0 {
		_ = json.Unmarshal(slgRallyCreateAsk.GetAttrSnapshotRaw(), &attrSnapshot)
	}

	// 2. 初始化集结房间状态并登记队长为首位已抵达成员
	rallyState.RallyID = slgRallyCreateAsk.GetRallyId()
	rallyState.ServerID = slgRallyCreateAsk.GetServerId()
	rallyState.AllianceID = slgRallyCreateAsk.GetAllianceId()
	rallyState.AllianceTag = slgRallyCreateAsk.GetAllianceTag()
	rallyState.HomeSectorID = slgRallyCreateAsk.GetHomeSectorId()
	rallyState.LeaderPlayerID = slgRallyCreateAsk.GetLeaderPlayerId()
	rallyState.LeaderName = slgRallyCreateAsk.GetLeaderName()
	rallyState.LeaderCityX = slgRallyCreateAsk.GetLeaderCityX()
	rallyState.LeaderCityY = slgRallyCreateAsk.GetLeaderCityY()
	rallyState.TargetObjID = slgRallyCreateAsk.GetTargetObjId()
	rallyState.TargetTroopID = slgRallyCreateAsk.GetTargetTroopId()
	rallyState.TargetName = slgRallyCreateAsk.GetTargetName()
	rallyState.TargetX = slgRallyCreateAsk.GetTargetX()
	rallyState.TargetY = slgRallyCreateAsk.GetTargetY()
	rallyState.State = 1
	rallyState.LaunchTimeMs = clock.NowMillis() + int64(prepareSeconds)*1000
	rallyState.MaxTroops = maxTroops
	rallyState.Members = map[int64]*rallymodel.RallyMember{
		slgRallyCreateAsk.GetLeaderPlayerId(): {
			PlayerID:     slgRallyCreateAsk.GetLeaderPlayerId(),
			Nickname:     slgRallyCreateAsk.GetLeaderName(),
			TroopID:      slgRallyCreateAsk.GetLeaderTroopId(),
			HeroIDs:      append([]int32(nil), slgRallyCreateAsk.GetHeroIds()...),
			Units:        units,
			TroopCount:   leaderCount,
			HomeCityX:    slgRallyCreateAsk.GetLeaderCityX(),
			HomeCityY:    slgRallyCreateAsk.GetLeaderCityY(),
			Arrived:      true,
			AttrSnapshot: attrSnapshot,
		},
	}
	rallyState.MemberOrder = []int64{slgRallyCreateAsk.GetLeaderPlayerId()}

	// 3. 序列化集结房间详情并返回
	rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(rallyState))
	return &rpcpb.SlgRallyCreateAnswer{Ok: true, PayloadRaw: rallyInfoBytes}, nil
}

/*
功能: HandleJoinRallyRoom 盟友报名加入集结房间（登记为驰援行军中，待部队抵达队长主城后转为已集结）
*/
func (slgRallyManager *SlgRallyManager) HandleJoinRallyRoom(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyJoinAsk *rpcpb.SlgRallyJoinAsk,
) (*rpcpb.SlgRallyJoinAnswer, error) {
	// 1. 校验集结状态、同盟权限、不可重复加入（含队长本人）与总兵力上限
	rallyState := slgRallyActor.State
	if rallyState.State != 1 {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
	}
	if slgRallyJoinAsk.GetAllianceId() != rallyState.AllianceID {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
	}
	if slgRallyJoinAsk.GetPlayerId() == rallyState.LeaderPlayerID {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
	}
	if _, alreadyJoined := rallyState.Members[slgRallyJoinAsk.GetPlayerId()]; alreadyJoined {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
	}
	units := cloneUnitMap(slgRallyJoinAsk.GetUnits())
	var joinCount int32
	for _, count := range units {
		joinCount += count
	}
	if slgRallyManager.slgRallyProtoManager.TotalRallyTroops(rallyState)+joinCount > rallyState.MaxTroops {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_FULL)}, nil
	}

	// 2. 登记盟友为驰援行军中（Arrived=false），估算抵达队长主城时间并返回队长集合点坐标
	var attrSnapshot world.SlgBattleAttrSnapshot
	if len(slgRallyJoinAsk.GetAttrSnapshotRaw()) > 0 {
		_ = json.Unmarshal(slgRallyJoinAsk.GetAttrSnapshotRaw(), &attrSnapshot)
	}
	distTiles := math.Hypot(
		float64(rallyState.LeaderCityX-slgRallyJoinAsk.GetHomeCityX()),
		float64(rallyState.LeaderCityY-slgRallyJoinAsk.GetHomeCityY()),
	)
	estimatedArriveMs := clock.NowMillis() + int64(math.Max(1000, distTiles/2.5*1000))
	rallyState.Members[slgRallyJoinAsk.GetPlayerId()] = &rallymodel.RallyMember{
		PlayerID:     slgRallyJoinAsk.GetPlayerId(),
		Nickname:     slgRallyJoinAsk.GetNickname(),
		TroopID:      slgRallyJoinAsk.GetTroopId(),
		HeroIDs:      append([]int32(nil), slgRallyJoinAsk.GetHeroIds()...),
		Units:        units,
		TroopCount:   joinCount,
		HomeCityX:    slgRallyJoinAsk.GetHomeCityX(),
		HomeCityY:    slgRallyJoinAsk.GetHomeCityY(),
		Arrived:      false,
		ArriveTimeMs: estimatedArriveMs,
		AttrSnapshot: attrSnapshot,
	}
	rallyState.MemberOrder = append(rallyState.MemberOrder, slgRallyJoinAsk.GetPlayerId())

	rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(rallyState))
	return &rpcpb.SlgRallyJoinAnswer{
		Ok:             true,
		PayloadRaw:     rallyInfoBytes,
		LeaderCityX:    rallyState.LeaderCityX,
		LeaderCityY:    rallyState.LeaderCityY,
		LeaderPlayerId: rallyState.LeaderPlayerID,
	}, nil
}

/*
功能: HandleMarkRallyMemberArrived 确认驰援成员部队抵达队长主城并异步通知大地图摘除行军实体（迟到/被踢则令大地图掉头返城）
*/
func (slgRallyManager *SlgRallyManager) HandleMarkRallyMemberArrived(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyArriveAsk *rpcpb.SlgRallyArriveAsk,
) (*rpcpb.SlgRallyArriveAnswer, error) {
	// 1. 校验集结状态与成员及部队 ID 匹配，若房间已发车或成员已被踢则令大地图原路召回部队
	rallyState := slgRallyActor.State
	member := rallyState.Members[slgRallyArriveAsk.GetPlayerId()]
	if rallyState.State != 1 || member == nil || (slgRallyArriveAsk.GetTroopId() > 0 && member.TroopID != slgRallyArriveAsk.GetTroopId()) {
		if slgRallyManager.rallyLaunchCallback != nil && slgRallyArriveAsk.GetTroopId() > 0 {
			slgRallyManager.rallyLaunchCallback.PostSlgMapActorRecallTroop(slgRallyArriveAsk.GetPlayerId(), slgRallyArriveAsk.GetTroopId())
		}
		return &rpcpb.SlgRallyArriveAnswer{Ok: false}, nil
	}
	// 2. 原子标记成员已抵达汇合，并异步通知 SlgMapActor 摘除已入城的驰援部队实体
	if !member.Arrived {
		member.Arrived = true
		member.ArriveTimeMs = 0
		if slgRallyManager.rallyLaunchCallback != nil && member.TroopID > 0 {
			slgRallyManager.rallyLaunchCallback.PostSlgMapActorConsumeRallyTroop(member.TroopID)
		}
	}
	return &rpcpb.SlgRallyArriveAnswer{Ok: true}, nil
}

/*
功能: HandleLeaveRallyRoom 驰援盟友在抵达前中途撤军或大地图落队失败时从集结房间移出未抵达成员
*/
func (slgRallyManager *SlgRallyManager) HandleLeaveRallyRoom(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyLeaveAsk *rpcpb.SlgRallyLeaveAsk,
) (*rpcpb.SlgRallyLeaveAnswer, error) {
	// 1. 仅允许移除尚未抵达队长主城的驰援成员（已抵达成员由队长踢出或解散处理）
	rallyState := slgRallyActor.State
	member := rallyState.Members[slgRallyLeaveAsk.GetPlayerId()]
	if member == nil || member.Arrived || (slgRallyLeaveAsk.GetTroopId() > 0 && member.TroopID != slgRallyLeaveAsk.GetTroopId()) {
		return &rpcpb.SlgRallyLeaveAnswer{Ok: false}, nil
	}
	// 2. 从集结成员表与顺序列表中移除，兵力由 SlgMapActor 返城后自动结算
	delete(rallyState.Members, slgRallyLeaveAsk.GetPlayerId())
	removePlayerFromMemberOrder(rallyState, slgRallyLeaveAsk.GetPlayerId())
	return &rpcpb.SlgRallyLeaveAnswer{Ok: true}, nil
}

/*
功能: HandleKickOrCancelRally 队长踢出指定集结成员或解散整场集结（已抵达直退回城，行军中通知大地图掉头返城）
*/
func (slgRallyManager *SlgRallyManager) HandleKickOrCancelRally(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyKickCancelAsk *rpcpb.SlgRallyKickCancelAsk,
) (*rpcpb.SlgRallyKickCancelAnswer, error) {
	// 1. 校验集结状态与队长操作权限
	rallyState := slgRallyActor.State
	if rallyState.State != 1 {
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
	}
	if slgRallyKickCancelAsk.GetOperatorId() != rallyState.LeaderPlayerID {
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
	}

	// 2. 执行整场解散退兵/召回或单个成员踢出退兵/召回
	if slgRallyKickCancelAsk.GetCancelAll() {
		rallyState.State = 4
		for _, playerID := range rallyState.MemberOrder {
			if member, ok := rallyState.Members[playerID]; ok {
				slgRallyManager.releaseOrRefundMember(member)
			}
		}
		rallyState.Members = map[int64]*rallymodel.RallyMember{}
		rallyState.MemberOrder = nil
		rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(rallyState))
		slgRallyManager.postSlgRallyMgrActorUnregister(rallyState.AllianceID, rallyState.RallyID)
		slgRallyActor.Close()
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: true, PayloadRaw: rallyInfoBytes}, nil
	}
	if slgRallyKickCancelAsk.GetTargetId() == rallyState.LeaderPlayerID {
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
	}
	if member, ok := rallyState.Members[slgRallyKickCancelAsk.GetTargetId()]; ok {
		delete(rallyState.Members, slgRallyKickCancelAsk.GetTargetId())
		removePlayerFromMemberOrder(rallyState, slgRallyKickCancelAsk.GetTargetId())
		slgRallyManager.releaseOrRefundMember(member)
	}
	rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(rallyState))
	return &rpcpb.SlgRallyKickCancelAnswer{Ok: true, PayloadRaw: rallyInfoBytes}, nil
}

/*
功能: HandleTickRallyCountdown 1 秒周期驱动集结倒计时并在到期时合成大军发车（迟到部队自动掉头返城）
*/
func (slgRallyManager *SlgRallyManager) HandleTickRallyCountdown(
	slgRallyActor *rallyactor.SlgRallyActor,
	_ *rpcpb.SlgRallyTickAsk,
) (*rpcpb.SlgRallyTickAnswer, error) {
	// 1. 检查准备期集结是否到达发车时间，到期时合并已抵达成员兵力清单并召回仍在路上的迟到部队
	rallyState := slgRallyActor.State
	if rallyState.State == 1 && clock.NowMillis() >= rallyState.LaunchTimeMs {
		rallyState.State = 2
		mergedUnits := make(map[int32]int32)
		contributors := make([]world.SlgRallyContributor, 0, len(rallyState.MemberOrder))
		leader := rallyState.Members[rallyState.LeaderPlayerID]
		for _, playerID := range rallyState.MemberOrder {
			member, ok := rallyState.Members[playerID]
			if !ok {
				continue
			}
			if !member.Arrived {
				delete(rallyState.Members, playerID)
				slgRallyManager.releaseOrRefundMember(member)
				continue
			}
			for unitID, count := range member.Units {
				mergedUnits[unitID] += count
			}
			contributors = append(contributors, world.SlgRallyContributor{
				PlayerID:     member.PlayerID,
				Nickname:     member.Nickname,
				TroopID:      member.TroopID,
				HomeCityX:    member.HomeCityX,
				HomeCityY:    member.HomeCityY,
				HeroIDs:      append([]int32(nil), member.HeroIDs...),
				InitialUnits: cloneUnitMap(member.Units),
			})
		}
		// 2. 通过异步回调通知大地图生成集结大军并关闭当前集结房间 Actor
		if slgRallyManager.rallyLaunchCallback != nil && leader != nil && len(mergedUnits) > 0 {
			slgRallyManager.rallyLaunchCallback.PostSlgMapActorLaunchRallyArmy(RallyLaunchPayload{
				RallyID:        rallyState.RallyID,
				AllianceID:     rallyState.AllianceID,
				AllianceTag:    rallyState.AllianceTag,
				HomeSectorID:   rallyState.HomeSectorID,
				LeaderPlayerID: rallyState.LeaderPlayerID,
				LeaderName:     rallyState.LeaderName,
				LeaderTroopID:  leader.TroopID,
				StartX:         rallyState.LeaderCityX,
				StartY:         rallyState.LeaderCityY,
				TargetObjID:    rallyState.TargetObjID,
				TargetTroopID:  rallyState.TargetTroopID,
				TargetX:        rallyState.TargetX,
				TargetY:        rallyState.TargetY,
				HeroIDs:        leader.HeroIDs,
				MergedUnits:    mergedUnits,
				Contributors:   contributors,
				AttrSnapshot:   leader.AttrSnapshot,
			})
		}
		slgRallyManager.postSlgRallyMgrActorUnregister(rallyState.AllianceID, rallyState.RallyID)
		slgRallyActor.Close()
	}
	return &rpcpb.SlgRallyTickAnswer{Ok: true}, nil
}

/*
功能: HandleQueryRallyDetail 查询单个集结房间的实时详情视图
*/
func (slgRallyManager *SlgRallyManager) HandleQueryRallyDetail(
	slgRallyActor *rallyactor.SlgRallyActor,
	_ *rpcpb.SlgRallyQueryAsk,
) (*rpcpb.SlgRallyQueryAnswer, error) {
	if slgRallyActor.State == nil || slgRallyActor.State.State <= 0 {
		return &rpcpb.SlgRallyQueryAnswer{Ok: false}, nil
	}
	rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(slgRallyActor.State))
	return &rpcpb.SlgRallyQueryAnswer{Ok: true, PayloadRaw: rallyInfoBytes}, nil
}

/*
功能: HandleShutdownRallyRoom 优雅停服时安全退还已抵达成员兵力并关闭 SlgRallyActor（未抵达部队随大地图持久化重启后自动返城）
*/
func (slgRallyManager *SlgRallyManager) HandleShutdownRallyRoom(slgRallyActor *rallyactor.SlgRallyActor) (*rpcpb.SlgRallyShutdownAnswer, error) {
	if slgRallyActor.State != nil {
		if slgRallyActor.State.State == 1 {
			for _, member := range slgRallyActor.State.Members {
				if member.Arrived {
					slgRallyManager.postPlayerActorRefundMember(member)
				}
			}
		}
		slgRallyManager.postSlgRallyMgrActorUnregister(slgRallyActor.State.AllianceID, slgRallyActor.State.RallyID)
	}
	slgRallyActor.Close()
	return &rpcpb.SlgRallyShutdownAnswer{Ok: true}, nil
}
