package game

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	accounthandler "simplegoactor/server/game/modules/account/handler"
	accountmgr "simplegoactor/server/game/modules/account/manager"
	"simplegoactor/server/game/modules/actorhandler"
	"simplegoactor/server/game/modules/gomoku"
	gomokuhandler "simplegoactor/server/game/modules/gomoku/handler"
	gomokumgr "simplegoactor/server/game/modules/gomoku/manager"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	playerhandler "simplegoactor/server/game/modules/player/handler"
	playermgr "simplegoactor/server/game/modules/player/manager"
	gamerpc "simplegoactor/server/game/modules/rpc"
	"simplegoactor/server/game/modules/session"
	sessionhandler "simplegoactor/server/game/modules/session/handler"
	sessionmgr "simplegoactor/server/game/modules/session/manager"
)

// RegisterGame 统一注册 Game 逻辑服全部单例与客户端协议路由到 DI 容器（零 init()，一屏看清）
func RegisterGame(container *di.Container) {
	dispatcher := &network.ClientMsgDispatcher{}

	container.Provide(
		// 网络网关与客户端协议分发器
		dispatcher,
		&network.WSServerService{},

		// 领域 Manager & Service（零构造函数，小写字段 `inject:""` 自动注入）
		&sessionmgr.SessionManager{},
		&session.SessionService{},
		&playermgr.PlayerManager{},
		&player.PlayerService{},
		&gomokumgr.GomokuManager{},
		&gomoku.GomokuService{},
		&accountmgr.AccountManager{},
		&account.AccountService{},

		// ActorHandler（自动触发 RegisterActorHandlers）
		&actorhandler.SessionActorHandler{},
		&actorhandler.AccountActorHandler{},
		&actorhandler.PlayerActorHandler{},

		// 对外 gRPC 服务（自动挂载到 GRPCServer）
		&gamerpc.GameRpcImpl{},
	)

	// 统一绑定全部客户端协议 Handler（同时纳入 DI 注入与路由分发，重复 MsgId 编译期报错，遗漏启动期报错）
	network.BindHandlers(container, dispatcher, map[clientpb.MsgId]any{
		clientpb.MsgId_HEART_REQ:               &sessionhandler.MsgHeartHandler{},
		clientpb.MsgId_ACCOUNT_LOGIN_REQ:       &accounthandler.MsgAccountLoginHandler{},
		clientpb.MsgId_SECTOR_LIST_REQ:         &accounthandler.MsgSectorListHandler{},
		clientpb.MsgId_PLAYER_LOGIN_REQ:        &accounthandler.MsgPlayerLoginHandler{},
		clientpb.MsgId_DAILY_CLAIM_REQ:         &playerhandler.MsgDailyClaimHandler{},
		clientpb.MsgId_GOMOKU_MATCH_START_REQ:  &gomokuhandler.MsgGomokuMatchStartHandler{},
		clientpb.MsgId_GOMOKU_MATCH_CANCEL_REQ: &gomokuhandler.MsgGomokuMatchCancelHandler{},
		clientpb.MsgId_GOMOKU_MOVE_REQ:         &gomokuhandler.MsgGomokuMoveHandler{},
		clientpb.MsgId_GOMOKU_RESIGN_REQ:       &gomokuhandler.MsgGomokuResignHandler{},
		clientpb.MsgId_GOMOKU_DRAW_OFFER_REQ:   &gomokuhandler.MsgGomokuDrawOfferHandler{},
		clientpb.MsgId_GOMOKU_DRAW_RESPOND_REQ: &gomokuhandler.MsgGomokuDrawRespondHandler{},
	})
}
