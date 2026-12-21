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

	//功能：（Game.PlayerActor -> Game.SlgRallyActor）创建联盟集结房间并锁定队长初始出兵。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyCreateAsk, *rpcpb.SlgRallyCreateAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleCreateRallyRoom)

	//功能：（Game.PlayerActor -> Game.SlgRallyActor）盟友派兵加入进行中的联盟集结房间。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyJoinAsk, *rpcpb.SlgRallyJoinAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleJoinRallyRoom)

	//功能：（Game.PlayerActor -> Game.SlgRallyActor）队长踢出指定成员或解散整场集结并全额退兵。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyKickCancelAsk, *rpcpb.SlgRallyKickCancelAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleKickOrCancelRally)

	//功能：（Game.PlayerActor -> Game.SlgRallyActor）查询单个集结房间的实时详情视图。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyQueryAsk, *rpcpb.SlgRallyQueryAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleQueryRallyDetail)

	/***************非玩家请求***************/

	//功能：（Game.SlgRegionActor -> Game.SlgRallyActor）标记集结成员部队抵达队长主城。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyArriveAsk, *rpcpb.SlgRallyArriveAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleMarkRallyMemberArrived)

	//功能：（Game.SlgRallyService 1秒定时器 -> Game.SlgRallyActor）驱动集结倒计时并在到期时合成大军发车。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyTickAsk, *rpcpb.SlgRallyTickAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleTickRallyCountdown)

	//功能：（Game.SlgRallyService.Stop -> Game.SlgRallyActor）优雅停服时安全退还集结成员兵力并关闭 SlgRallyActor。
	actor.ProtoRequest[*rpcpb.SlgRallyShutdownAsk, *rpcpb.SlgRallyShutdownAnswer](rallyBuilder, slgRallyActorHandler.slgRallyService.HandleShutdownRallyRoom)
}
