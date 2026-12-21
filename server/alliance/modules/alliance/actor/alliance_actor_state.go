package actor

import "simplegoactor/server/common/db"

/*
单个联盟的内存完整状态（由该 AllianceActor 主循环独占读写）
*/
type AllianceActorState struct {
	Loaded          bool                           //Actor 内存状态是否已从持久化库懒加载完成
	Alliance        *db.DbAlliance                 //联盟主持久化文档对象
	MemberMap       map[int64]*db.DbAllianceMember //联盟成员映射表（玩家 ID -> 成员文档）
	MemberOnlineMap map[int64]bool                 //联盟成员实时在线状态缓存映射
	ApplyMap        map[int64]*db.DbAllianceApply  //待审批的入盟申请映射表（玩家 ID -> 申请记录）
	HelpMap         map[string]*db.DbAllianceHelp  // helpId(playerId:queueId) -> help
	Logs            []*db.DbAllianceLog            //联盟近期动态日志列表
}
