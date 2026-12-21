package actor

import "fmt"

/*
单场实时战斗 Actor 唯一标识
*/
type SlgBattleActorID struct {
	BattleID int64 //战局唯一 ID
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (slgBattleActorID SlgBattleActorID) String() string {
	return fmt.Sprintf("SlgBattleActor(%d)", slgBattleActorID.BattleID)
}
