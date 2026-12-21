package actor

import "simplegoactor/server/alliance/modules/alliancemgr/model"

/*
单区服联盟管理 Actor 内存状态（严格隔离当前 SectorID）
*/
type AllianceMgrActorState struct {
	Loaded                 bool                                  //Actor 内存状态是否已从持久化库懒加载完成
	AllianceID2SummaryMap  map[int64]*model.AllianceSummaryIndex //本服联盟 ID 到联盟摘要索引的映射表
	PlayerID2AllianceIDMap map[int64]int64                       //玩家 ID 到所属联盟 ID 的快速反查映射
	SectorNameUsedMap      map[string]int64                      //小写联盟名称到联盟 ID 的重名占用映射
	SectorTagUsedMap       map[string]int64                      //小写联盟简称到联盟 ID 的重名占用映射
}
