package actorhandler

import (
	"simplegoactor/server/center/modules/slgkvk"
	kvkactor "simplegoactor/server/center/modules/slgkvk/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点 KvK 赛季总控 SlgKvkSupervisorActor 消息注册器（实现 di.ActorHandler）
*/
type SlgKvkSupervisorActorHandler struct {
	actorManager  *actor.ActorManager   `inject:""` //向 Actor 引擎挂载 SlgKvkSupervisorActor 邮箱消息处理器
	slgKvkService *slgkvk.SlgKvkService `inject:""` //处理 KvK 赛季五阶段赛程状态机、积分统计与返乡调度
}

/*
功能: RegisterActorHandlers 注册 SlgKvkSupervisorActor 全部邮箱消息处理器
*/
func (slgKvkSupervisorActorHandler *SlgKvkSupervisorActorHandler) RegisterActorHandlers() {
	kvkBuilder := actor.ServeWith[kvkactor.SlgKvkSupervisorActorID, *kvkactor.SlgKvkSupervisorActorState](slgKvkSupervisorActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Center.SlgKvkSupervisorActor）查询当前 KvK 赛季阶段、个人积分与各区服阵营积分。
	actor.ProtoRequestSpawn[*rpcpb.KvkActorGetInfoAsk, *rpcpb.KvkActorGetInfoAnswer](kvkBuilder, slgKvkSupervisorActorHandler.slgKvkService.HandleQueryKvkSeasonInfo)

	/***************非玩家请求***************/

	//功能：（Portal.GmManager -> Center.SlgKvkSupervisorActor）GM 手动推进或切换至指定 KvK 赛程阶段。
	actor.ProtoRequestSpawn[*rpcpb.KvkActorAdvanceAsk, *rpcpb.KvkActorAdvanceAnswer](kvkBuilder, slgKvkSupervisorActorHandler.slgKvkService.HandleAdvanceKvkPhase)

	//功能：（Center.SlgKvkService 定时驱动 -> Center.SlgKvkSupervisorActor）2 秒周期逻辑时钟检查并自动切换到期赛程阶段。
	actor.ProtoRequestSpawn[*rpcpb.KvkActorTickAsk, *rpcpb.KvkActorTickAnswer](kvkBuilder, slgKvkSupervisorActorHandler.slgKvkService.HandleTickKvkSchedule)

	//功能：（Center.SlgKvkService.Stop -> Center.SlgKvkSupervisorActor）优雅停服时持久化赛季状态并关闭 KvK 总控协调器。
	actor.ProtoRequest[*rpcpb.CenterKvkShutdownAsk, *rpcpb.CenterKvkShutdownAnswer](kvkBuilder, slgKvkSupervisorActorHandler.slgKvkService.HandleShutdownKvkSupervisor)
}
