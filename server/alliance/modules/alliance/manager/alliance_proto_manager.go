package manager

import (
	"sort"

	allianceactor "simplegoactor/server/alliance/modules/alliance/actor"
	"simplegoactor/server/common/proto/clientpb"
)

/*
独立联盟服联盟详情、成员与审批列表的客户端 Protobuf 视图组装管理器
*/
type AllianceProtoManager struct{}

/*
功能: BuildDetailProto 将 AllianceActor 状态快照组装为客户端完整联盟详情协议结构
*/
func (allianceProtoManager *AllianceProtoManager) BuildDetailProto(
	state *allianceactor.AllianceActorState,
	maxMembers int32,
	territoryLimit int32,
) *clientpb.AllianceDetail {
	// 1. 校验联盟主文档并组装按职级与战力降序排列的成员列表
	allianceDoc := state.Alliance
	if allianceDoc == nil {
		return nil
	}
	members := make([]*clientpb.AllianceMemberInfo, 0, len(state.MemberMap))
	for _, member := range state.MemberMap {
		members = append(members, &clientpb.AllianceMemberInfo{
			PlayerId:        member.PlayerID,
			Nickname:        member.Nickname,
			Rank:            member.Rank,
			OfficialType:    member.OfficialType,
			Power:           member.Power,
			DonatePoints:    member.DonatePoints,
			CurrentServerId: member.CurrentServerID,
			Online:          state.MemberOnlineMap[member.PlayerID],
		})
	}
	sort.Slice(members, func(i, j int) bool {
		if members[i].Rank != members[j].Rank {
			return members[i].Rank > members[j].Rank
		}
		return members[i].Power > members[j].Power
	})

	// 2. 组装按申请时间倒序排列的入盟申请列表与联盟动态日志
	applies := make([]*clientpb.AllianceApplyInfo, 0, len(state.ApplyMap))
	for _, apply := range state.ApplyMap {
		applies = append(applies, &clientpb.AllianceApplyInfo{
			PlayerId:  apply.PlayerID,
			Nickname:  apply.Nickname,
			Power:     apply.Power,
			Message:   apply.Message,
			AppliedAt: apply.AppliedAt,
		})
	}
	sort.Slice(applies, func(i, j int) bool {
		return applies[i].AppliedAt > applies[j].AppliedAt
	})

	logs := make([]*clientpb.AllianceLogItem, 0, len(state.Logs))
	for _, logItem := range state.Logs {
		logs = append(logs, &clientpb.AllianceLogItem{
			CreatedAt: logItem.CreatedAt,
			Content:   logItem.Content,
		})
	}

	// 3. 深拷贝科技进度映射并封装完整联盟详情视图返回
	techLevels := allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels)
	techExp := make(map[int32]int64, len(allianceDoc.TechExp))
	for techID, expVal := range allianceDoc.TechExp {
		techExp[techID] = expVal
	}

	return &clientpb.AllianceDetail{
		Brief: &clientpb.AllianceBrief{
			AllianceId:  allianceDoc.AllianceID,
			SectorId:    allianceDoc.SectorID,
			Name:        allianceDoc.Name,
			Tag:         allianceDoc.Tag,
			Notice:      allianceDoc.Notice,
			LeaderId:    allianceDoc.LeaderID,
			LeaderName:  allianceDoc.LeaderName,
			MemberCount: int32(len(state.MemberMap)),
			MaxMembers:  maxMembers,
			Power:       allianceDoc.Power,
		},
		Level:          allianceDoc.Level,
		TerritoryCount: allianceDoc.TerritoryCount,
		TerritoryLimit: territoryLimit,
		TechLevels:     techLevels,
		TechExp:        techExp,
		Members:        members,
		Applies:        applies,
		Logs:           logs,
	}
}

/*
功能: CloneTechLevels 深拷贝联盟科技等级映射表供 RPC 回包与广播快照使用
*/
func (allianceProtoManager *AllianceProtoManager) CloneTechLevels(src map[int32]int32) map[int32]int32 {
	out := make(map[int32]int32, len(src))
	for techID, level := range src {
		out[techID] = level
	}
	return out
}
