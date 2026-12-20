package rpc

import (
	"context"

	"google.golang.org/grpc"

	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/account"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/player"
)

// GameRpcImpl Game 逻辑服对外 gRPC 服务实现（实现 di.GRPCRegistrar）
type GameRpcImpl struct {
	rpcpb.UnimplementedGameRpcServiceServer
	accountService *account.AccountService `inject:""`
	playerService  *player.PlayerService   `inject:""`
	gomokuService  *gomoku.GomokuService   `inject:""`
}

// RegisterGRPC 自动挂载 GameRpcService 到节点 gRPC Server
func (gameRpcImpl *GameRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterGameRpcServiceServer(grpcServer, gameRpcImpl)
}

// 功能：接收其他 Game 节点发起的跨服账号互踢请求
func (gameRpcImpl *GameRpcImpl) KickAccount(
	_ context.Context,
	gameKickAccountAsk *rpcpb.GameKickAccountAsk,
) (*rpcpb.GameKickAccountAnswer, error) {
	return gameRpcImpl.accountService.RequestKickAccount(gameKickAccountAsk)
}

// 功能：接收 Room/Center 投递的玩家下行推送消息
func (gameRpcImpl *GameRpcImpl) PushClientMsg(
	_ context.Context,
	gamePushClientMsgAsk *rpcpb.GamePushClientMsgAsk,
) (*rpcpb.GamePushClientMsgAnswer, error) {
	return gameRpcImpl.playerService.RequestPushClientMsg(gamePushClientMsgAsk)
}

// 功能：接收 Center 通知五子棋匹配成功并绑定房间路由
func (gameRpcImpl *GameRpcImpl) GomokuMatchSuccess(
	_ context.Context,
	gameGomokuMatchSuccessAsk *rpcpb.GameGomokuMatchSuccessAsk,
) (*rpcpb.GameGomokuMatchSuccessAnswer, error) {
	return gameRpcImpl.gomokuService.RequestMatchSuccess(gameGomokuMatchSuccessAsk)
}

// 功能：接收 Room 回调在线玩家执行五子棋终局结算
func (gameRpcImpl *GameRpcImpl) GomokuSettle(
	_ context.Context,
	gameGomokuSettleAsk *rpcpb.GameGomokuSettleAsk,
) (*rpcpb.GameGomokuSettleAnswer, error) {
	return gameRpcImpl.gomokuService.RequestGomokuSettle(gameGomokuSettleAsk)
}
