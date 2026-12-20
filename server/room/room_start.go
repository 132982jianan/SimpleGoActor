package room

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/room/modules/actorhandler"
	"simplegoactor/server/room/modules/gomoku"
	roommgr "simplegoactor/server/room/modules/gomoku/manager"
	roomrpc "simplegoactor/server/room/modules/rpc"
)

// RegisterRoom 统一注册 Room 对局服全部单例到 DI 容器
func RegisterRoom(container *di.Container) {
	container.Provide(
		// 领域 Manager & Service
		&roommgr.GomokuRoomManager{},
		&gomoku.GomokuRoomService{},

		// ActorHandler（自动触发 RegisterActorHandlers）
		&actorhandler.GomokuRoomActorHandler{},

		// 对外 gRPC 服务（自动挂载到 GRPCServer）
		&roomrpc.GomokuRoomRpcImpl{},
	)
}
