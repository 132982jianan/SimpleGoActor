package manager

import (
	playersub "simplegoactor/server/common/db/subdoc/player"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player/model"
)

/*
SLG 内城队列与统帅数据的客户端 Protobuf 视图组装管理器
*/
type SlgCityProtoManager struct{}

/*
功能: ToQueueProto 将持久化内城队列实体转换为客户端协议队列视图结构
*/
func (slgCityProtoManager *SlgCityProtoManager) ToQueueProto(queue playersub.SlgQueue) *clientpb.SlgQueueInfo {
	return &clientpb.SlgQueueInfo{
		QueueId:       queue.QueueID,
		QueueType:     queue.QueueType,
		TargetId:      queue.TargetID,
		TargetLevel:   queue.TargetLevel,
		StartTimeMs:   queue.StartTimeMs,
		FinishTimeMs:  queue.FinishTimeMs,
		HelpCount:     queue.HelpCount,
		MaxHelpCount:  queue.MaxHelpCount,
		HelpRequested: queue.HelpRequested,
	}
}

/*
功能: ToHeroProto 将持久化统帅实体转换为客户端协议统帅详情视图结构
*/
func (slgCityProtoManager *SlgCityProtoManager) ToHeroProto(hero *playersub.SlgHero) *clientpb.SlgHeroInfo {
	return &clientpb.SlgHeroInfo{
		HeroId:          hero.HeroID,
		Level:           hero.Level,
		Exp:             hero.Exp,
		Star:            hero.Star,
		ActiveSkillLv:   hero.ActiveSkillLv,
		PassiveSkillLv:  hero.PassiveSkillLv,
		LeadCapacity:    model.HeroLeadCapacity(hero),
		DeployedTroopId: hero.DeployedTroopID,
	}
}
