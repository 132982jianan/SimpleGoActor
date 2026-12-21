package actor

import "simplegoactor/server/common/db"

/*
KvK 五阶段状态机内存态（Idle -> Preview -> Preparing -> Fighting -> Settling -> Idle）
*/
type SlgKvkSupervisorActorState struct {
	Loaded       bool           //Actor 内存状态是否已从持久化库懒加载完成
	State        *db.DbKvkState //实体、部队、集结或 Actor 当前状态
	ReturningKvk bool           //是否处于 KvK 赛季结束返乡清理状态
}
