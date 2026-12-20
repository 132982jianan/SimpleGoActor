package center

import (
	"simplegoactor/server/center/modules/actorhandler"
	"simplegoactor/server/center/modules/gomokumatch"
	"simplegoactor/server/center/modules/gomokuroommgr"
	centerrpc "simplegoactor/server/center/modules/rpc"
	"simplegoactor/server/common"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
)

// CenterStart Center 中心服唯一模块启动入口
type CenterStart struct {
	Common         *common.CommonStart
	RoomMgrService *gomokuroommgr.GomokuRoomMgrService
	MatchService   *gomokumatch.GomokuMatchService
}

// NewCenterStart 组装 Center 节点全部领域服务单例、Actor 处理器与 gRPC 接口
func NewCenterStart(commonStart *common.CommonStart) *CenterStart {
	roomMgrService := singleton.Register(gomokuroommgr.NewGomokuRoomMgrService(commonStart.ActorManager))
	matchService := singleton.Register(gomokumatch.NewGomokuMatchService(
		commonStart.ActorManager,
		roomMgrService,
		commonStart.IDService,
	))

	actorhandler.RegisterGomokuRoomMgrActorHandlers()
	actorhandler.RegisterGomokuMatchActorHandlers()

	centerRpcImpl := centerrpc.NewCenterRpcImpl(matchService, roomMgrService)
	rpcpb.RegisterCenterRpcServiceServer(commonStart.GRPCServer.Server(), centerRpcImpl)

	commonStart.Lifecycle.Register(roomMgrService)
	commonStart.Lifecycle.Register(matchService)

	return &CenterStart{
		Common:         commonStart,
		RoomMgrService: roomMgrService,
		MatchService:   matchService,
	}
}
