package center

import (
	"simplegoactor/server/center/modules/actorhandler"
	"simplegoactor/server/center/modules/crosschat"
	crosschatmgr "simplegoactor/server/center/modules/crosschat/manager"
	"simplegoactor/server/center/modules/crossrank"
	crossrankmgr "simplegoactor/server/center/modules/crossrank/manager"
	"simplegoactor/server/center/modules/mail"
	mailmgr "simplegoactor/server/center/modules/mail/manager"
	centerrpc "simplegoactor/server/center/modules/rpc"
	"simplegoactor/server/center/modules/slgkvk"
	kvkmgr "simplegoactor/server/center/modules/slgkvk/manager"
	"simplegoactor/server/common/di"
)

/*
功能: RegisterCenter 统一注册 Center 跨服协调服全部单例、ActorHandler 与 gRPC 服务到 DI 容器
*/
func RegisterCenter(container *di.Container) {
	container.Provide(
		// 领域 Manager & Service
		&mailmgr.MailProtoManager{},
		&mailmgr.MailManager{},
		&mail.MailService{},
		&crosschatmgr.CrossChatManager{},
		&crosschat.CrossChatService{},
		&crossrankmgr.CrossRankManager{},
		&crossrank.CrossRankService{},
		&kvkmgr.SlgKvkManager{},
		&slgkvk.SlgKvkService{},

		// ActorHandler（自动触发 RegisterActorHandlers）
		&actorhandler.CenterActorHandler{},

		// 对外 gRPC 服务（自动挂载到 GRPCServer，同时负责启动恢复逻辑时钟）
		&centerrpc.CenterRpcImpl{},
	)
}
