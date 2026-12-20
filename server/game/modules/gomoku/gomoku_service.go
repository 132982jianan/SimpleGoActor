package gomoku

import (
	"context"
	"errors"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/gomoku/manager"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/session"
)

// GomokuService Game 侧五子棋接入领域对外唯一服务入口
type GomokuService struct {
	actorManager  *actor.ActorManager
	gomokuManager *manager.GomokuManager
}

// NewGomokuService 创建 Game 侧五子棋领域服务
func NewGomokuService(
	selfGameNodeID int32,
	gomokuConfig config.GomokuConfig,
	actorManager *actor.ActorManager,
	sessionService *session.SessionService,
) *GomokuService {
	return &GomokuService{
		actorManager:  actorManager,
		gomokuManager: manager.NewGomokuManager(selfGameNodeID, gomokuConfig, sessionService),
	}
}

// 功能：接收 Center RPC 通知玩家匹配成功
func (gomokuService *GomokuService) RequestMatchSuccess(
	ctx context.Context,
	ask *rpcpb.GameGomokuMatchSuccessAsk,
) (*rpcpb.GameGomokuMatchSuccessAnswer, error) {
	matchAnswer, err := actor.CallProto[*rpcpb.PlayerGomokuMatchSuccessAnswer](
		ctx,
		gomokuService.actorManager,
		playeractor.PlayerActorID{PlayerID: ask.GetPlayerId()},
		&rpcpb.PlayerGomokuMatchSuccessAsk{
			RoomId:     ask.GetRoomId(),
			RoomNodeId: ask.GetRoomNodeId(),
			MyColor:    ask.GetMyColor(),
		},
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.GameGomokuMatchSuccessAnswer{Accepted: false}, nil
	}
	if err != nil {
		return nil, err
	}
	return &rpcpb.GameGomokuMatchSuccessAnswer{Accepted: matchAnswer.GetAccepted()}, nil
}

// 功能：接收 Room RPC 回调在线玩家终局结算
func (gomokuService *GomokuService) RequestGomokuSettle(
	ctx context.Context,
	ask *rpcpb.GameGomokuSettleAsk,
) (*rpcpb.GameGomokuSettleAnswer, error) {
	settleAnswer, err := actor.CallProto[*rpcpb.PlayerGomokuSettleAnswer](
		ctx,
		gomokuService.actorManager,
		playeractor.PlayerActorID{PlayerID: ask.GetPlayerId()},
		&rpcpb.PlayerGomokuSettleAsk{
			RoomId:         ask.GetRoomId(),
			Reason:         ask.GetReason(),
			WinnerColor:    ask.GetWinnerColor(),
			WinnerPlayerId: ask.GetWinnerPlayerId(),
			WinningLine:    ask.GetWinningLine(),
			ScoreDelta:     ask.GetScoreDelta(),
			ResultType:     ask.GetResultType(),
		},
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.GameGomokuSettleAnswer{Settled: false}, nil
	}
	if err != nil {
		return nil, err
	}
	return &rpcpb.GameGomokuSettleAnswer{Settled: settleAnswer.GetSettled()}, nil
}

// 功能：PlayerActor 邮箱内同步处理开始匹配请求
func (gomokuService *GomokuService) HandleMatchStart(playerActor *playeractor.PlayerActor, request *clientpb.GomokuMatchStartReq) {
	gomokuService.gomokuManager.HandleMatchStart(playerActor, request)
}

// 功能：PlayerActor 邮箱内同步处理取消匹配请求
func (gomokuService *GomokuService) HandleMatchCancel(playerActor *playeractor.PlayerActor, request *clientpb.GomokuMatchCancelReq) {
	gomokuService.gomokuManager.HandleMatchCancel(playerActor, request)
}

// 功能：PlayerActor 邮箱内同步处理落子请求
func (gomokuService *GomokuService) HandleMove(playerActor *playeractor.PlayerActor, request *clientpb.GomokuMoveReq) {
	gomokuService.gomokuManager.HandleMove(playerActor, request)
}

// 功能：PlayerActor 邮箱内同步处理主动认输请求
func (gomokuService *GomokuService) HandleResign(playerActor *playeractor.PlayerActor, request *clientpb.GomokuResignReq) {
	gomokuService.gomokuManager.HandleResign(playerActor, request)
}

// 功能：PlayerActor 邮箱内同步处理发起求和请求
func (gomokuService *GomokuService) HandleDrawOffer(playerActor *playeractor.PlayerActor, request *clientpb.GomokuDrawOfferReq) {
	gomokuService.gomokuManager.HandleDrawOffer(playerActor, request)
}

// 功能：PlayerActor 邮箱内同步处理回应求和请求
func (gomokuService *GomokuService) HandleDrawRespond(playerActor *playeractor.PlayerActor, request *clientpb.GomokuDrawRespondReq) {
	gomokuService.gomokuManager.HandleDrawRespond(playerActor, request)
}

// 功能：PlayerActor 邮箱内同步处理匹配成功通知
func (gomokuService *GomokuService) HandlePlayerMatchSuccess(_ context.Context, playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerGomokuMatchSuccessAsk) (*rpcpb.PlayerGomokuMatchSuccessAnswer, error) {
	return gomokuService.gomokuManager.HandlePlayerMatchSuccess(playerActor, ask)
}

// 功能：PlayerActor 邮箱内同步处理终局结算
func (gomokuService *GomokuService) HandlePlayerGomokuSettle(_ context.Context, playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerGomokuSettleAsk) (*rpcpb.PlayerGomokuSettleAnswer, error) {
	return gomokuService.gomokuManager.HandlePlayerGomokuSettle(playerActor, ask)
}
