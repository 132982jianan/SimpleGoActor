package actor

/*
联盟管理 Actor 缓存的轻量分服索引条目
*/
type AllianceSummaryIndex struct {
	AllianceID  int64  //联盟唯一 ID
	SectorID    int32  //逻辑区服 ID（常规服 1~5）
	Name        string //实体、角色、联盟或赛季名称
	Tag         string //联盟简称标签
	Notice      string //联盟公告文本
	LeaderID    int64  //盟主玩家 ID
	LeaderName  string //盟主或集结队长角色昵称
	MemberCount int32  //联盟当前成员人数
	Power       int64  //综合战力数值
}

/*
单区服联盟管理 Actor 内存状态（严格隔离当前 SectorID）
*/
type AllianceMgrActorState struct {
	Loaded                 bool                            //Actor 内存状态是否已从持久化库懒加载完成
	AllianceID2SummaryMap  map[int64]*AllianceSummaryIndex //本服联盟 ID 到联盟摘要索引的映射表
	PlayerID2AllianceIDMap map[int64]int64                 //玩家 ID 到所属联盟 ID 的快速反查映射
	SectorNameUsedMap      map[string]int64                //lowerName -> allianceId
	SectorTagUsedMap       map[string]int64                //lowerTag -> allianceId
}
