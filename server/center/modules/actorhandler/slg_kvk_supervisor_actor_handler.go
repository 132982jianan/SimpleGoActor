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

	//功能：（Game.PlayerActor / Portal.GmManager -> Center.SlgKvkSupervisorActor）处理 KvK 赛程查询、阶段推进、积分累计与赛季结算。
	actor.ProtoRequestSpawn[*rpcpb.CenterKvkOpAsk, *rpcpb.CenterKvkOpAnswer](kvkBuilder, slgKvkSupervisorActorHandler.slgKvkService.HandleKvkOp)

	/***************非玩家请求***************/

	//功能：（Center.SlgKvkService.Stop -> Center.SlgKvkSupervisorActor）优雅停服时持久化赛季状态并关闭 KvK 总控协调器。
	actor.ProtoRequest[*rpcpb.CenterKvkShutdownAsk, *rpcpb.CenterKvkShutdownAnswer](kvkBuilder, slgKvkSupervisorActorHandler.slgKvkService.HandleKvkShutdown)
}
