package game

import (
	"simplegoactor/server/common"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/account"
	_ "simplegoactor/server/game/modules/account/handler"
	"simplegoactor/server/game/modules/actorhandler"
	"simplegoactor/server/game/modules/gomoku"
	_ "simplegoactor/server/game/modules/gomoku/handler"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	_ "simplegoactor/server/game/modules/player/handler"
	gamerpc "simplegoactor/server/game/modules/rpc"
	"simplegoactor/server/game/modules/session"
	_ "simplegoactor/server/game/modules/session/handler"
)

// GameStart Game 逻辑服唯一模块启动入口
type GameStart struct {
	Common         *common.CommonStart
	Dispatcher     *network.ClientMsgDispatcher
	SessionService *session.SessionService
	PlayerService  *player.PlayerService
	GomokuService  *gomoku.GomokuService
	AccountService *account.AccountService
	WSServer       *network.WSServerService
}

// NewGameStart 组装 Game 节点全部领域服务单例、Actor 处理器、gRPC 与 WS 网关
// 各业务领域的客户端请求处理器通过包 init() 自动注册到 network.DefaultDispatcher()，无需在此逐一传参绑定。
func NewGameStart(commonStart *common.CommonStart) *GameStart {
	appConfig := commonStart.Config
	selfInfo := commonStart.EtcdService.SelfInfo()

	dispatcher := singleton.Register(network.DefaultDispatcher())
	sessionService := singleton.Register(session.NewSessionService(commonStart.ActorManager, dispatcher))
	playerService := singleton.Register(player.NewPlayerService(
		appConfig.Node.ID,
		appConfig.Gomoku,
		commonStart.ActorManager,
		dispatcher,
		commonStart.PlayerRepo,
		sessionService,
	))
	gomokuService := singleton.Register(gomoku.NewGomokuService(
		appConfig.Node.ID,
		appConfig.Gomoku,
		commonStart.ActorManager,
		sessionService,
	))
	accountService := singleton.Register(account.NewAccountService(
		appConfig.Node.ID,
		selfInfo.StartInstant,
		appConfig.Gomoku,
		commonStart.ActorManager,
		dispatcher,
		commonStart.AccountRepo,
		commonStart.PlayerRepo,
		commonStart.IDService,
		sessionService,
		playerService,
	))

	// 会话断开时异步通知 AccountService 释放账号占位并刷盘玩家数据
	sessionService.SetOnSessionClosed(func(sessionID int64, accountName string) {
		accountService.NotifySessionClosed(sessionID, accountName)
	})
	// 非 Session 归属的客户端上行消息，由业务层按 Session -> Account -> Player 逐层转发
	sessionService.SetOnAccountClientMsg(func(accountName string, sessionID int64, msgID int32, seq int32, body []byte) {
		accountService.NotifyAccountClientMsg(accountName, sessionID, msgID, seq, body)
	})

	// 校验全部奇数客户端请求协议（*_REQ）均已完成业务 Handler 注册
	if err := dispatcher.ValidateAllRequestsRegistered(); err != nil {
		panic(err)
	}

	// 1. 注册全部 Actor 消息处理器（无参调用，内部通过 singleton.Get[T]() 获取依赖）
	actorhandler.RegisterSessionActorHandlers()
	actorhandler.RegisterAccountActorHandlers()
	actorhandler.RegisterPlayerActorHandlers()

	// 2. 注册 Game 对外 gRPC 服务
	gameRpcImpl := gamerpc.NewGameRpcImpl(accountService, playerService, gomokuService)
	rpcpb.RegisterGameRpcServiceServer(commonStart.GRPCServer.Server(), gameRpcImpl)

	// 3. 创建 WebSocket 网关
	wsServer := network.NewWSServerService(
		appConfig.Node.ListenWSPort(),
		appConfig.Gomoku.WSReadTimeoutSec,
		appConfig.Gomoku.WSWriteTimeoutSec,
		network.WSConnectionHooks{
			OnHandshakeDone: sessionService.NotifySessionConnected,
			OnClientMsg:     sessionService.NotifyClientMsg,
			OnDisconnected:  sessionService.NotifySessionDisconnected,
		},
	)

	// 4. 按启动顺序注册 Lifecycle（停服时严格逆序：WS -> Session -> Account -> Player -> Cluster -> Etcd -> Mongo）
	commonStart.Lifecycle.Register(playerService)
	commonStart.Lifecycle.Register(accountService)
	commonStart.Lifecycle.Register(sessionService)
	commonStart.Lifecycle.Register(wsServer)

	return &GameStart{
		Common:         commonStart,
		Dispatcher:     dispatcher,
		SessionService: sessionService,
		PlayerService:  playerService,
		GomokuService:  gomokuService,
		AccountService: accountService,
		WSServer:       wsServer,
	}
}
