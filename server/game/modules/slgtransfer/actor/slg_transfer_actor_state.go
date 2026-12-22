package actor

import "simplegoactor/server/game/modules/slgtransfer/model"

/*
本服跨服切服一次性票据缓存内存状态（由 SlgTransferActor 串行无锁独占）
*/
type SlgTransferActorState struct {
	TokenMap map[string]*model.TransferTokenEntry //跨服切服一次性登录 Token 缓存表（token -> 凭证条目）
}
