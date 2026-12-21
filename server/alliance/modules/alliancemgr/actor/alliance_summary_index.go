package actor

/*
联盟管理 Actor 缓存的轻量分服索引条目
*/
type AllianceSummaryIndex struct {
	AllianceID  int64  //联盟唯一 ID
	SectorID    int32  //逻辑区服 ID（常规服 1~5）
	Name        string //联盟名称
	Tag         string //联盟简称标签
	Notice      string //联盟公告文本
	LeaderID    int64  //盟主玩家 ID
	LeaderName  string //盟主角色昵称
	MemberCount int32  //联盟当前成员人数
	Power       int64  //联盟综合总战力
}
