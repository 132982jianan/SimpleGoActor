package room

import (
	"simplegoactor/server/common"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/room/modules/actorhandler"
	"simplegoactor/server/room/modules/gomoku"
	roomrpc "simplegoactor/server/room/modules/rpc"
)

// RoomStart Room 对局服唯一模块启动入口
type RoomStart struct {
	Common      *common.CommonStart
	RoomService *gomoku.GomokuRoomService
}

// NewRoomStart 组装 Room 节点全部领域服务单例、Actor 处理器与 gRPC 接口
func NewRoomStart(commonStart *common.CommonStart) *RoomStart {
	roomService := singleton.Register(gomoku.NewGomokuRoomService(
		commonStart.ActorManager,
		commonStart.Config.Gomoku,
		commonStart.PlayerRepo,
	))

	actorhandler.RegisterGomokuRoomActorHandlers()

	roomRpcImpl := roomrpc.NewGomokuRoomRpcImpl(roomService)
	rpcpb.RegisterGomokuRoomRpcServiceServer(commonStart.GRPCServer.Server(), roomRpcImpl)

	commonStart.Lifecycle.Register(roomService)

	return &RoomStart{
		Common:      commonStart,
		RoomService: roomService,
	}
}
