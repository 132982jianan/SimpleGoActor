package manager

import (
	"simplegoactor/server/common/proto/clientpb"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
)

/*
SLG 联盟集结状态的客户端 Protobuf 视图组装管理器
*/
type SlgRallyProtoManager struct{}

/*
功能: TotalRallyTroops 统计当前集结房间内所有已参与成员的总兵力数
*/
func (slgRallyProtoManager *SlgRallyProtoManager) TotalRallyTroops(state *rallyactor.SlgRallyActorState) int32 {
	var total int32
	for _, member := range state.Members {
		total += member.TroopCount
	}
	return total
}

/*
功能: ToRallyInfoProto 将 SlgRallyActor 内存集结状态转换为客户端集结详情视图
*/
func (slgRallyProtoManager *SlgRallyProtoManager) ToRallyInfoProto(state *rallyactor.SlgRallyActorState) *clientpb.SlgRallyInfo {
	// 1. 按加入顺序遍历成员表并组装客户端成员视图列表
	members := make([]*clientpb.SlgRallyMemberInfo, 0, len(state.MemberOrder))
	for _, playerID := range state.MemberOrder {
		member, ok := state.Members[playerID]
		if !ok {
			continue
		}
		var leadHero int32
		if len(member.HeroIDs) > 0 {
			leadHero = member.HeroIDs[0]
		}
		members = append(members, &clientpb.SlgRallyMemberInfo{
			PlayerId:     member.PlayerID,
			Nickname:     member.Nickname,
			LeadHeroId:   leadHero,
			Troops:       member.TroopCount,
			Arrived:      member.Arrived,
			ArriveTimeMs: member.ArriveTimeMs,
		})
	}
	// 2. 汇总集结基础元信息、总兵力与成员明细并返回 Protobuf 视图
	return &clientpb.SlgRallyInfo{
		RallyId:        state.RallyID,
		ServerId:       state.ServerID,
		AllianceId:     state.AllianceID,
		LeaderPlayerId: state.LeaderPlayerID,
		LeaderName:     state.LeaderName,
		TargetObjId:    state.TargetObjID,
		TargetName:     state.TargetName,
		TargetX:        state.TargetX,
		TargetY:        state.TargetY,
		State:          state.State,
		LaunchTimeMs:   state.LaunchTimeMs,
		TotalTroops:    slgRallyProtoManager.TotalRallyTroops(state),
		MaxTroops:      state.MaxTroops,
		Members:        members,
		LeaderCityX:    state.LeaderCityX,
		LeaderCityY:    state.LeaderCityY,
	}
}
