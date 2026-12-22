package actor

import "fmt"

/*
单个联盟集结索引管理 Actor 唯一 ID（按联盟 ID 分片，不同联盟零竞争，空闲自动关闭）
*/
type SlgRallyMgrActorID struct {
	AllianceID int64 //所属联盟唯一 ID
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (slgRallyMgrActorID SlgRallyMgrActorID) String() string {
	return fmt.Sprintf("SlgRallyMgrActor(%d)", slgRallyMgrActorID.AllianceID)
}
