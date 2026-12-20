package model

import "simplegoactor/server/common/proto/clientpb"

// MatchEntry 匹配队列中的单个玩家排队记录
type MatchEntry struct {
	PlayerID   int64
	GameNodeID int32
	Brief      *clientpb.PlayerBrief
}
