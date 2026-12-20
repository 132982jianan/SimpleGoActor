package center

import (
	"simplegoactor/server/center/modules/actorhandler"
	"simplegoactor/server/center/modules/gomokumatch"
	matchmgr "simplegoactor/server/center/modules/gomokumatch/manager"
	"simplegoactor/server/center/modules/gomokuroommgr"
	roommgrmgr "simplegoactor/server/center/modules/gomokuroommgr/manager"
	centerrpc "simplegoactor/server/center/modules/rpc"
	"simplegoactor/server/common/di"
)

// RegisterCenter 统一注册 Center 中心服全部单例到 DI 容器
func RegisterCenter(container *di.Container) {
	container.Provide(
		// 领域 Manager & Service
		&roommgrmgr.GomokuRoomMgrManager{},
		&gomokuroommgr.GomokuRoomMgrService{},
		&matchmgr.GomokuMatchManager{},
		&gomokumatch.GomokuMatchService{},

		// ActorHandler（自动触发 RegisterActorHandlers）
		&actorhandler.GomokuRoomMgrActorHandler{},
		&actorhandler.GomokuMatchActorHandler{},

		// 对外 gRPC 服务（自动挂载到 GRPCServer）
		&centerrpc.CenterRpcImpl{},
	)
}
