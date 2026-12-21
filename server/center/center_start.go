package center

import (
	"simplegoactor/server/center/modules/actorhandler"
	"simplegoactor/server/center/modules/chat"
	chatmgr "simplegoactor/server/center/modules/chat/manager"
	"simplegoactor/server/center/modules/mail"
	mailmgr "simplegoactor/server/center/modules/mail/manager"
	"simplegoactor/server/center/modules/rank"
	rankmgr "simplegoactor/server/center/modules/rank/manager"
	centerrpc "simplegoactor/server/center/modules/rpc"
	"simplegoactor/server/center/modules/slgkvk"
	kvkmgr "simplegoactor/server/center/modules/slgkvk/manager"
	"simplegoactor/server/common/di"
)

/*
功能: Init 统一注册 Center 跨服协调服全部单例、ActorHandler 与 gRPC 服务到 DI 容器
*/
func Init(container *di.Container) {
	container.Provide(
		////////// 全局邮件与战报领域（3）//////////
		&mailmgr.MailProtoManager{}, //将邮件持久化文档转换为客户端 MailItem Protobuf
		&mailmgr.MailManager{},      //在 MailActor 内串行处理发件、查询、已读、幂等领奖核销与删除
		&mail.MailService{},         //全局跨服邮件与战报领域对外唯一服务入口

		////////// 跨服聊天与跨服排行领域（4）//////////
		&chatmgr.ChatManager{}, //在 ChatActor 内维护跨服聊天历史与全服实时广播
		&chat.ChatService{},    //Center 聊天领域对外唯一服务入口
		&rankmgr.RankManager{}, //在 RankActor 内维护 KvK 个人/联盟/区服内存跳表三榜
		&rank.RankService{},    //Center 排行榜领域对外唯一服务入口

		////////// KvK 赛季总控领域（2）//////////
		&kvkmgr.SlgKvkManager{}, //驱动 KvK 五阶段赛程状态机、节流分批返乡与赛季结算发奖
		&slgkvk.SlgKvkService{}, //KvK 跨服战场总控领域对外唯一服务入口

		////////// 本节点全部 ActorHandler 注册器（4）//////////
		&actorhandler.SlgKvkSupervisorActorHandler{}, //向 ActorManager 绑定 SlgKvkSupervisorActor 邮箱消息处理器
		&actorhandler.MailActorHandler{},             //向 ActorManager 绑定 MailActor 邮箱消息处理器
		&actorhandler.ChatActorHandler{},             //向 ActorManager 绑定 ChatActor 邮箱消息处理器
		&actorhandler.RankActorHandler{},             //向 ActorManager 绑定 RankActor 邮箱消息处理器

		////////// 对外 gRPC 服务（1）//////////
		&centerrpc.CenterRpcImpl{}, //Center 对外 gRPC 接口实现（兼负责启动恢复与广播逻辑时钟）
	)
}
