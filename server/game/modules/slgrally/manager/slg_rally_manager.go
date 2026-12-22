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
)

/*
集结发车时回调大地图 SlgMapActor 生成集结大军的接口（由 SlgWorldService 自动注入）
*/
type RallyLaunchCallback interface {
	PostLaunchRallyArmy(launch RallyLaunchPayload)
}

/*
在 SlgRallyActor 邮箱内串行仲裁集结全生命周期（绝不吞兵）
*/
type SlgRallyManager struct {
	rallyLaunchCallback  RallyLaunchCallback   `inject:"optional"` //回调 SlgWorldService 在大地图生成集结大军
	slgRallyProtoManager *SlgRallyProtoManager `inject:""`         //统计集结兵力并组装客户端集结视图 Protobuf
}

/*
功能: SetLaunchCallback 注入集结发车时回调大地图生成集结大军的回调接口
*/
func (slgRallyManager *SlgRallyManager) SetLaunchCallback(cb RallyLaunchCallback) {
	slgRallyManager.rallyLaunchCallback = cb
}

/*
功能: refundMember 集结解散或踢人时将指定成员投入的兵力与统帅安全退还回城
*/
func (slgRallyManager *SlgRallyManager) refundMember(member *rallymodel.RallyMember) {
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
func cloneUnitMap(src map[int32]int32) map[int32]int32 {
	out := make(map[int32]int32, len(src))
	for unitID, count := range src {
		if count > 0 {
			out[unitID] = count
		}
	}
	return out
}

/*
功能: HandleCreateRallyRoom 创建联盟集结房间并锁定队长初始出兵
*/
func (slgRallyManager *SlgRallyManager) HandleCreateRallyRoom(
	slgRallyActor *rallyactor.SlgRallyActor,
	ask *rpcpb.SlgRallyCreateAsk,
) (*rpcpb.SlgRallyCreateAnswer, error) {
	// 1. 校验集结准备时长与容量上限，解析队长战斗属性快照
	state := slgRallyActor.State
	prepSec := ask.GetPrepareSec()
	if prepSec != 60 && prepSec != 180 && prepSec != 300 {
		prepSec = 60
	}
	maxTroops := ask.GetMaxTroops()
	if maxTroops < 10000 {
		maxTroops = 20000
	}
	units := cloneUnitMap(ask.GetUnits())
	var leaderCount int32
	for _, count := range units {
		leaderCount += count
	}
	var attrSnapshot world.SlgBattleAttrSnapshot
	if len(ask.GetAttrSnapshotRaw()) > 0 {
		_ = json.Unmarshal(ask.GetAttrSnapshotRaw(), &attrSnapshot)
	}

	// 2. 初始化集结房间状态并登记队长为首位已抵达成员
	state.RallyID = ask.GetRallyId()
	state.ServerID = ask.GetServerId()
	state.AllianceID = ask.GetAllianceId()
	state.AllianceTag = ask.GetAllianceTag()
	state.HomeSectorID = ask.GetHomeSectorId()
	state.LeaderPlayerID = ask.GetLeaderPlayerId()
	state.LeaderName = ask.GetLeaderName()
	state.LeaderCityX = ask.GetLeaderCityX()
	state.LeaderCityY = ask.GetLeaderCityY()
	state.TargetObjID = ask.GetTargetObjId()
	state.TargetTroopID = ask.GetTargetTroopId()
	state.TargetName = ask.GetTargetName()
	state.TargetX = ask.GetTargetX()
	state.TargetY = ask.GetTargetY()
	state.State = 1
	state.LaunchTimeMs = clock.NowMillis() + int64(prepSec)*1000
	state.MaxTroops = maxTroops
	state.Members = map[int64]*rallymodel.RallyMember{
		ask.GetLeaderPlayerId(): {
			PlayerID:     ask.GetLeaderPlayerId(),
			Nickname:     ask.GetLeaderName(),
			HeroIDs:      append([]int32(nil), ask.GetHeroIds()...),
			Units:        units,
			TroopCount:   leaderCount,
			HomeCityX:    ask.GetLeaderCityX(),
			HomeCityY:    ask.GetLeaderCityY(),
			Arrived:      true,
			AttrSnapshot: attrSnapshot,
		},
	}
	state.MemberOrder = []int64{ask.GetLeaderPlayerId()}

	// 3. 序列化集结房间详情并返回
	raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
	return &rpcpb.SlgRallyCreateAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleJoinRallyRoom 盟友派兵加入进行中的联盟集结房间
*/
func (slgRallyManager *SlgRallyManager) HandleJoinRallyRoom(
	slgRallyActor *rallyactor.SlgRallyActor,
	ask *rpcpb.SlgRallyJoinAsk,
) (*rpcpb.SlgRallyJoinAnswer, error) {
	// 1. 校验集结状态、同盟权限与集结总兵力上限
	state := slgRallyActor.State
	if state.State != 1 {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
	}
	if ask.GetAllianceId() != state.AllianceID {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
	}
	units := cloneUnitMap(ask.GetUnits())
	var joinCount int32
	for _, count := range units {
		joinCount += count
	}
	if slgRallyManager.slgRallyProtoManager.TotalRallyTroops(state)+joinCount > state.MaxTroops {
		return &rpcpb.SlgRallyJoinAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_FULL)}, nil
	}

	// 2. 合并或登记盟友成员出征信息
	var attrSnapshot world.SlgBattleAttrSnapshot
	if len(ask.GetAttrSnapshotRaw()) > 0 {
		_ = json.Unmarshal(ask.GetAttrSnapshotRaw(), &attrSnapshot)
	}
	if existing, ok := state.Members[ask.GetPlayerId()]; ok {
		for unitID, count := range units {
			existing.Units[unitID] += count
		}
		existing.TroopCount += joinCount
		existing.Arrived = true
	} else {
		state.Members[ask.GetPlayerId()] = &rallymodel.RallyMember{
			PlayerID:     ask.GetPlayerId(),
			Nickname:     ask.GetNickname(),
			HeroIDs:      append([]int32(nil), ask.GetHeroIds()...),
			Units:        units,
			TroopCount:   joinCount,
			HomeCityX:    ask.GetHomeCityX(),
			HomeCityY:    ask.GetHomeCityY(),
			Arrived:      true,
			AttrSnapshot: attrSnapshot,
		}
		state.MemberOrder = append(state.MemberOrder, ask.GetPlayerId())
	}

	raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
	return &rpcpb.SlgRallyJoinAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleMarkRallyMemberArrived 标记集结成员抵达队长主城（迟到则自动全额退兵零吞兵）
*/
func (slgRallyManager *SlgRallyManager) HandleMarkRallyMemberArrived(
	slgRallyActor *rallyactor.SlgRallyActor,
	ask *rpcpb.SlgRallyArriveAsk,
) (*rpcpb.SlgRallyArriveAnswer, error) {
	// 1. 查找目标集结成员，不存在时直接拒绝
	state := slgRallyActor.State
	member := state.Members[ask.GetPlayerId()]
	if member == nil {
		return &rpcpb.SlgRallyArriveAnswer{Ok: false}, nil
	}
	// 2. 若集结已发车或解散则自动全额退还迟到成员兵力，否则标记已抵达
	if state.State != 1 {
		delete(state.Members, ask.GetPlayerId())
		slgRallyManager.refundMember(member)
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
	ask *rpcpb.SlgRallyKickCancelAsk,
) (*rpcpb.SlgRallyKickCancelAnswer, error) {
	// 1. 校验集结状态与队长操作权限
	state := slgRallyActor.State
	if state.State != 1 {
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
	}
	if ask.GetOperatorId() != state.LeaderPlayerID {
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
	}

	// 2. 执行整场解散全额退兵或单个成员踢出退兵
	if ask.GetCancelAll() {
		state.State = 4
		for _, playerID := range state.MemberOrder {
			if member, ok := state.Members[playerID]; ok {
				slgRallyManager.refundMember(member)
			}
		}
		state.Members = map[int64]*rallymodel.RallyMember{}
		raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
		slgRallyActor.Close()
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: true, PayloadRaw: raw}, nil
	}
	if ask.GetTargetId() == state.LeaderPlayerID {
		return &rpcpb.SlgRallyKickCancelAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
	}
	if member, ok := state.Members[ask.GetTargetId()]; ok {
		delete(state.Members, ask.GetTargetId())
		slgRallyManager.refundMember(member)
	}
	raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
	return &rpcpb.SlgRallyKickCancelAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleTickRallyCountdown 1 秒周期驱动集结倒计时并在到期时合成大军发车
*/
func (slgRallyManager *SlgRallyManager) HandleTickRallyCountdown(
	slgRallyActor *rallyactor.SlgRallyActor,
	_ *rpcpb.SlgRallyTickAsk,
) (*rpcpb.SlgRallyTickAnswer, error) {
	// 1. 检查准备期集结是否到达发车时间，到期时合并已抵达成员兵力并退还迟到者
	state := slgRallyActor.State
	if state.State == 1 && clock.NowMillis() >= state.LaunchTimeMs {
		state.State = 2
		mergedUnits := make(map[int32]int32)
		leader := state.Members[state.LeaderPlayerID]
		for _, playerID := range state.MemberOrder {
			member, ok := state.Members[playerID]
			if !ok {
				continue
			}
			if !member.Arrived {
				slgRallyManager.refundMember(member)
				delete(state.Members, playerID)
				continue
			}
			for unitID, count := range member.Units {
				mergedUnits[unitID] += count
			}
		}
		// 2. 通过异步回调通知大地图生成集结大军并关闭当前集结房间 Actor
		if slgRallyManager.rallyLaunchCallback != nil && leader != nil && len(mergedUnits) > 0 {
			slgRallyManager.rallyLaunchCallback.PostLaunchRallyArmy(RallyLaunchPayload{
				RallyID:        state.RallyID,
				AllianceID:     state.AllianceID,
				AllianceTag:    state.AllianceTag,
				HomeSectorID:   state.HomeSectorID,
				LeaderPlayerID: state.LeaderPlayerID,
				LeaderName:     state.LeaderName,
				StartX:         state.LeaderCityX,
				StartY:         state.LeaderCityY,
				TargetObjID:    state.TargetObjID,
				TargetTroopID:  state.TargetTroopID,
				TargetX:        state.TargetX,
				TargetY:        state.TargetY,
				HeroIDs:        leader.HeroIDs,
				MergedUnits:    mergedUnits,
				AttrSnapshot:   leader.AttrSnapshot,
			})
		}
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
	raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(slgRallyActor.State))
	return &rpcpb.SlgRallyQueryAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleShutdownRallyRoom 优雅停服时安全退还集结内全部兵力并关闭 SlgRallyActor
*/
func (slgRallyManager *SlgRallyManager) HandleShutdownRallyRoom(slgRallyActor *rallyactor.SlgRallyActor) (*rpcpb.SlgRallyShutdownAnswer, error) {
	if slgRallyActor.State != nil && slgRallyActor.State.State == 1 {
		for _, member := range slgRallyActor.State.Members {
			slgRallyManager.refundMember(member)
		}
	}
	slgRallyActor.Close()
	return &rpcpb.SlgRallyShutdownAnswer{Ok: true}, nil
}
