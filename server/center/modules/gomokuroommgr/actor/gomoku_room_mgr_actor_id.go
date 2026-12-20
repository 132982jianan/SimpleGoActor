package actor

// GomokuRoomMgrActorID 五子棋房间路由管理单例 ActorID
type GomokuRoomMgrActorID struct{}

// String 返回 ActorID 文本表示
func (GomokuRoomMgrActorID) String() string {
	return "GomokuRoomMgrActor(singleton)"
}
