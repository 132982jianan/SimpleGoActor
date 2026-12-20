package actor

// GomokuMatchActorID 五子棋全局匹配队列单例 ActorID
type GomokuMatchActorID struct{}

// String 返回 ActorID 文本表示
func (GomokuMatchActorID) String() string {
	return "GomokuMatchActor(singleton)"
}
