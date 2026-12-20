package actor

import "simplegoactor/server/center/modules/gomokumatch/model"

// GomokuMatchActorState 五子棋匹配队列单例 Actor 纯内存状态
type GomokuMatchActorState struct {
	Queue             []*model.MatchEntry
	PlayerID2EntryMap map[int64]*model.MatchEntry
}

// EnsureInitialized 延迟初始化队列与索引映射
func (matchState *GomokuMatchActorState) EnsureInitialized() {
	if matchState.PlayerID2EntryMap == nil {
		matchState.PlayerID2EntryMap = make(map[int64]*model.MatchEntry)
	}
}
