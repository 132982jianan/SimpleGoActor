package manager

import (
	"encoding/json"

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
集结发车时回调大地图 SlgMapActor 生成集结大军的接口（由 SlgWorldService 自动注入）
*/
type RallyLaunchCallback interface {
	PostSlgMapActorLaunchRallyArmy(launch RallyLaunchPayload)
}

/*
在 SlgRallyActor 邮箱内串行仲裁集结全生命周期（绝不吞兵）
*/
type SlgRallyManager struct {
	rallyLaunchCallback  RallyLaunchCallback             `inject:"optional"` //回调 SlgWorldService 在大地图生成集结大军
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
功能: SetLaunchCallback 注入集结发车时回调大地图生成集结大军的回调接口
*/
func (slgRallyManager *SlgRallyManager) SetLaunchCallback(rallyLaunchCallback RallyLaunchCallback) {
	slgRallyManager.rallyLaunchCallback = rallyLaunchCallback
}

/*
功能: postPlayerActorRefundMember 集结解散或踢人时异步通知 PlayerActor 将成员投入的兵力与统帅安全退还回城
*/
func (slgRallyManager *SlgRallyManager) postPlayerActorRefundMember(member *rallymodel.RallyMember) {
	if !actor.HasDefaultActorManager() || member == nil {
		return
	}
	_ = actor.PostProto(
		playeractor.PlayerActorID{PlayerID: member.PlayerID},
		&rpcpb.PlayerMarchReturnAsk{
			TroopId:        0,
			HeroIds:        member.HeroIDs,
			SurvivedTroops: member.Units,
		},
	)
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
功能: HandleJoinRallyRoom 盟友派兵加入进行中的联盟集结房间
*/
func (slgRallyManager *SlgRallyManager) HandleJoinRallyRoom(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyJoinAsk *rpcpb.SlgRallyJoinAsk,
) (*rpcpb.SlgRallyJoinAnswer, error) {
	// 1. 校验集结状态、同盟权限与集结总兵力上限
	rallyState := slgRallyActor.State
	if rallyState.State != 1 {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
	}
	if slgRallyJoinAsk.GetAllianceId() != rallyState.AllianceID {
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

	// 2. 合并或登记盟友成员出征信息
	var attrSnapshot world.SlgBattleAttrSnapshot
	if len(slgRallyJoinAsk.GetAttrSnapshotRaw()) > 0 {
		_ = json.Unmarshal(slgRallyJoinAsk.GetAttrSnapshotRaw(), &attrSnapshot)
	}
	if existingMember, ok := rallyState.Members[slgRallyJoinAsk.GetPlayerId()]; ok {
		for unitID, count := range units {
			existingMember.Units[unitID] += count
		}
		existingMember.TroopCount += joinCount
		existingMember.Arrived = true
	} else {
		rallyState.Members[slgRallyJoinAsk.GetPlayerId()] = &rallymodel.RallyMember{
			PlayerID:     slgRallyJoinAsk.GetPlayerId(),
			Nickname:     slgRallyJoinAsk.GetNickname(),
			HeroIDs:      append([]int32(nil), slgRallyJoinAsk.GetHeroIds()...),
			Units:        units,
			TroopCount:   joinCount,
			HomeCityX:    slgRallyJoinAsk.GetHomeCityX(),
			HomeCityY:    slgRallyJoinAsk.GetHomeCityY(),
			Arrived:      true,
			AttrSnapshot: attrSnapshot,
		}
		rallyState.MemberOrder = append(rallyState.MemberOrder, slgRallyJoinAsk.GetPlayerId())
	}

	rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(rallyState))
	return &rpcpb.SlgRallyJoinAnswer{Ok: true, PayloadRaw: rallyInfoBytes}, nil
}

/*
功能: HandleMarkRallyMemberArrived 标记集结成员抵达队长主城（迟到则自动全额退兵零吞兵）
*/
func (slgRallyManager *SlgRallyManager) HandleMarkRallyMemberArrived(
	slgRallyActor *rallyactor.SlgRallyActor,
	slgRallyArriveAsk *rpcpb.SlgRallyArriveAsk,
) (*rpcpb.SlgRallyArriveAnswer, error) {
	// 1. 查找目标集结成员，不存在时直接拒绝
	rallyState := slgRallyActor.State
	member := rallyState.Members[slgRallyArriveAsk.GetPlayerId()]
	if member == nil {
		return &rpcpb.SlgRallyArriveAnswer{Ok: false}, nil
	}
	// 2. 若集结已发车或解散则自动全额退还迟到成员兵力，否则标记已抵达
	if rallyState.State != 1 {
		delete(rallyState.Members, slgRallyArriveAsk.GetPlayerId())
		slgRallyManager.postPlayerActorRefundMember(member)
		return &rpcpb.SlgRallyArriveAnswer{Ok: false}, nil
	}
	member.Arrived = true
	return &rpcpb.SlgRallyArriveAnswer{Ok: true}, nil
}

/*
功能: HandleKickOrCancelRally 队长踢出指定集结成员或解散整场集结并全额退兵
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

	// 2. 执行整场解散全额退兵或单个成员踢出退兵
	if slgRallyKickCancelAsk.GetCancelAll() {
		rallyState.State = 4
		for _, playerID := range rallyState.MemberOrder {
			if member, ok := rallyState.Members[playerID]; ok {
				slgRallyManager.postPlayerActorRefundMember(member)
			}
		}
		rallyState.Members = map[int64]*rallymodel.RallyMember{}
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
		slgRallyManager.postPlayerActorRefundMember(member)
	}
	rallyInfoBytes, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(rallyState))
	return &rpcpb.SlgRallyKickCancelAnswer{Ok: true, PayloadRaw: rallyInfoBytes}, nil
}

/*
功能: HandleTickRallyCountdown 1 秒周期驱动集结倒计时并在到期时合成大军发车
*/
func (slgRallyManager *SlgRallyManager) HandleTickRallyCountdown(
	slgRallyActor *rallyactor.SlgRallyActor,
	_ *rpcpb.SlgRallyTickAsk,
) (*rpcpb.SlgRallyTickAnswer, error) {
	// 1. 检查准备期集结是否到达发车时间，到期时合并已抵达成员兵力并退还迟到者
	rallyState := slgRallyActor.State
	if rallyState.State == 1 && clock.NowMillis() >= rallyState.LaunchTimeMs {
		rallyState.State = 2
		mergedUnits := make(map[int32]int32)
		leader := rallyState.Members[rallyState.LeaderPlayerID]
		for _, playerID := range rallyState.MemberOrder {
			member, ok := rallyState.Members[playerID]
			if !ok {
				continue
			}
			if !member.Arrived {
				slgRallyManager.postPlayerActorRefundMember(member)
				delete(rallyState.Members, playerID)
				continue
			}
			for unitID, count := range member.Units {
				mergedUnits[unitID] += count
			}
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
				StartX:         rallyState.LeaderCityX,
				StartY:         rallyState.LeaderCityY,
				TargetObjID:    rallyState.TargetObjID,
				TargetTroopID:  rallyState.TargetTroopID,
				TargetX:        rallyState.TargetX,
				TargetY:        rallyState.TargetY,
				HeroIDs:        leader.HeroIDs,
				MergedUnits:    mergedUnits,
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
功能: HandleShutdownRallyRoom 优雅停服时安全退还集结内全部兵力并关闭 SlgRallyActor
*/
func (slgRallyManager *SlgRallyManager) HandleShutdownRallyRoom(slgRallyActor *rallyactor.SlgRallyActor) (*rpcpb.SlgRallyShutdownAnswer, error) {
	if slgRallyActor.State != nil {
		if slgRallyActor.State.State == 1 {
			for _, member := range slgRallyActor.State.Members {
				slgRallyManager.postPlayerActorRefundMember(member)
			}
		}
		slgRallyManager.postSlgRallyMgrActorUnregister(slgRallyActor.State.AllianceID, slgRallyActor.State.RallyID)
	}
	slgRallyActor.Close()
	return &rpcpb.SlgRallyShutdownAnswer{Ok: true}, nil
}
