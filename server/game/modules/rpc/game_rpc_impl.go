package rpc

import (
	"context"

	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/account"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/player"
)

// GameRpcImpl Game 逻辑服对外 gRPC 服务实现
type GameRpcImpl struct {
	rpcpb.UnimplementedGameRpcServiceServer
	accountService *account.AccountService
	playerService  *player.PlayerService
	gomokuService  *gomoku.GomokuService
}

// NewGameRpcImpl 创建 Game gRPC 服务实现
func NewGameRpcImpl(
	accountService *account.AccountService,
	playerService *player.PlayerService,
	gomokuService *gomoku.GomokuService,
) *GameRpcImpl {
	return &GameRpcImpl{
		accountService: accountService,
		playerService:  playerService,
		gomokuService:  gomokuService,
	}
}

// 功能：接收其他 Game 节点发起的跨服账号互踢请求
func (gameRpc *GameRpcImpl) KickAccount(
	ctx context.Context,
	ask *rpcpb.GameKickAccountAsk,
) (*rpcpb.GameKickAccountAnswer, error) {
	return gameRpc.accountService.RequestKickAccount(ctx, ask)
}

// 功能：接收 Room/Center 投递的玩家下行推送消息
func (gameRpc *GameRpcImpl) PushClientMsg(
	ctx context.Context,
	ask *rpcpb.GamePushClientMsgAsk,
) (*rpcpb.GamePushClientMsgAnswer, error) {
	return gameRpc.playerService.RequestPushClientMsg(ctx, ask)
}

// 功能：接收 Center 通知五子棋匹配成功并绑定房间路由
func (gameRpc *GameRpcImpl) GomokuMatchSuccess(
	ctx context.Context,
	ask *rpcpb.GameGomokuMatchSuccessAsk,
) (*rpcpb.GameGomokuMatchSuccessAnswer, error) {
	return gameRpc.gomokuService.RequestMatchSuccess(ctx, ask)
}

// 功能：接收 Room 回调在线玩家执行五子棋终局结算
func (gameRpc *GameRpcImpl) GomokuSettle(
	ctx context.Context,
	ask *rpcpb.GameGomokuSettleAsk,
) (*rpcpb.GameGomokuSettleAnswer, error) {
	return gameRpc.gomokuService.RequestGomokuSettle(ctx, ask)
}
