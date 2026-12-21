package actor

import "fmt"

/*
按业务区服ID区分的联盟管理 Actor 标识（每服独立索引、支持多联盟服水平分片）
*/
type AllianceMgrActorID struct {
	SectorID int32 //逻辑区服 ID（常规服 1~5）
}

/*
功能: String 返回可读标识
*/
func (allianceMgrActorID AllianceMgrActorID) String() string {
	return fmt.Sprintf("AllianceMgrActor(s%d)", allianceMgrActorID.SectorID)
}
