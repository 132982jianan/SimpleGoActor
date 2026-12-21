package actor

import "fmt"

/*
单个联盟 Actor 唯一标识
*/
type AllianceActorID struct {
	AllianceID int64 //联盟唯一 ID
}

/*
功能: String 返回可读标识
*/
func (allianceActorID AllianceActorID) String() string {
	return fmt.Sprintf("AllianceActor(%d)", allianceActorID.AllianceID)
}
