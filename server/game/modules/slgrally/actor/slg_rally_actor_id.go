package actor

import "fmt"

/*
单个联盟集结唯一 ID
*/
type SlgRallyActorID struct {
	RallyID int64 //联盟集结房间唯一 ID
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (slgRallyActorID SlgRallyActorID) String() string {
	return fmt.Sprintf("SlgRallyActor(%d)", slgRallyActorID.RallyID)
}
