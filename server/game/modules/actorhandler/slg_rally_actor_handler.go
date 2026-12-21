package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgrally"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
)

/*
Game 节点联盟集结仲裁者 SlgRallyActor 消息注册器（实现 di.ActorHandler）
*/
type SlgRallyActorHandler struct {
	actorManager    *actor.ActorManager       `inject:""` //向 Actor 引擎挂载 SlgRallyActor 邮箱消息处理器
	slgRallyService *slgrally.SlgRallyService `inject:""` //处理集结房间创建、加入、成员到达、踢人解散与倒计时发车
}

/*
功能: RegisterActorHandlers 注册 SlgRallyActor 全部邮箱消息处理器
*/
func (slgRallyActorHandler *SlgRallyActorHandler) RegisterActorHandlers() {
	rallyBuilder := actor.ServeWith[rallyactor.SlgRallyActorID, *rallyactor.SlgRallyActorState](slgRallyActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor / Game.SlgRegionActor -> Game.SlgRallyActor）串行处理联盟集结创建、加入、到达确认、踢人取消与到期发车。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyOpAsk, *rpcpb.SlgRallyOpAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleRallyOp)

	/***************非玩家请求***************/

	//功能：（Game.SlgRallyService.Stop -> Game.SlgRallyActor）优雅停服时安全退还集结成员兵力并关闭 SlgRallyActor。
	actor.ProtoRequest[*rpcpb.SlgRallyShutdownAsk, *rpcpb.SlgRallyShutdownAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleRallyShutdown)
}
