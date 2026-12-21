package actor

import "simplegoactor/server/game/modules/player/model"

/*
玩家在线状态（完全由 PlayerActor 主循环独占读写，零锁安全）
*/
type PlayerActorState struct {
	Player           *model.PlayerModel //玩家内存领域模型对象指针
	SessionID        int64              //客户端 WebSocket 会话唯一 ID
	Dirty            bool               //内存数据是否存在未持久化脏变更标记
	Transferring     bool               // 同构切服/迁服/KvK 搬迁冻结锁
	ActiveMarchCount int32              //当前大地图在外部队数量
}
