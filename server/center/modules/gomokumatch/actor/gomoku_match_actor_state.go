package actor

import "simplegoactor/server/center/modules/gomokumatch/model"

// GomokuMatchActorState 五子棋匹配队列单例 Actor 纯内存状态
type GomokuMatchActorState struct {
	Queue             []*model.MatchEntry
	PlayerID2EntryMap map[int64]*model.MatchEntry
}

// EnsureInitialized 延迟初始化队列与索引映射
func (gomokuMatchActorState *GomokuMatchActorState) EnsureInitialized() {
	if gomokuMatchActorState.PlayerID2EntryMap == nil {
		gomokuMatchActorState.PlayerID2EntryMap = make(map[int64]*model.MatchEntry)
	}
}
