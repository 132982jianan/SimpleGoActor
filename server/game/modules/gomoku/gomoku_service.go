package gomoku

import (
	"errors"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/gomoku/manager"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// GomokuService Game 侧五子棋接入领域对外唯一服务入口
type GomokuService struct {
	gomokuManager *manager.GomokuManager `inject:""`
}

// 功能：接收 Center RPC 通知玩家匹配成功
func (gomokuService *GomokuService) RequestMatchSuccess(
	gameGomokuMatchSuccessAsk *rpcpb.GameGomokuMatchSuccessAsk,
) (*rpcpb.GameGomokuMatchSuccessAnswer, error) {
	matchAnswer, err := actor.CallProto[*rpcpb.PlayerGomokuMatchSuccessAnswer](
		playeractor.PlayerActorID{PlayerID: gameGomokuMatchSuccessAsk.GetPlayerId()},
		&rpcpb.PlayerGomokuMatchSuccessAsk{
			RoomId:     gameGomokuMatchSuccessAsk.GetRoomId(),
			RoomNodeId: gameGomokuMatchSuccessAsk.GetRoomNodeId(),
			MyColor:    gameGomokuMatchSuccessAsk.GetMyColor(),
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
	gameGomokuSettleAsk *rpcpb.GameGomokuSettleAsk,
) (*rpcpb.GameGomokuSettleAnswer, error) {
	settleAnswer, err := actor.CallProto[*rpcpb.PlayerGomokuSettleAnswer](
		playeractor.PlayerActorID{PlayerID: gameGomokuSettleAsk.GetPlayerId()},
		&rpcpb.PlayerGomokuSettleAsk{
			RoomId:         gameGomokuSettleAsk.GetRoomId(),
			Reason:         gameGomokuSettleAsk.GetReason(),
			WinnerColor:    gameGomokuSettleAsk.GetWinnerColor(),
			WinnerPlayerId: gameGomokuSettleAsk.GetWinnerPlayerId(),
			WinningLine:    gameGomokuSettleAsk.GetWinningLine(),
			ScoreDelta:     gameGomokuSettleAsk.GetScoreDelta(),
			ResultType:     gameGomokuSettleAsk.GetResultType(),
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
func (gomokuService *GomokuService) HandleMatchStart(playerActor *playeractor.PlayerActor) {
	gomokuService.gomokuManager.HandleMatchStart(playerActor)
}

// 功能：PlayerActor 邮箱内同步处理取消匹配请求
func (gomokuService *GomokuService) HandleMatchCancel(playerActor *playeractor.PlayerActor) {
	gomokuService.gomokuManager.HandleMatchCancel(playerActor)
}

// 功能：PlayerActor 邮箱内同步处理落子请求
func (gomokuService *GomokuService) HandleMove(playerActor *playeractor.PlayerActor, gomokuMoveReq *clientpb.GomokuMoveReq) {
	gomokuService.gomokuManager.HandleMove(playerActor, gomokuMoveReq)
}

// 功能：PlayerActor 邮箱内同步处理主动认输请求
func (gomokuService *GomokuService) HandleResign(playerActor *playeractor.PlayerActor, gomokuResignReq *clientpb.GomokuResignReq) {
	gomokuService.gomokuManager.HandleResign(playerActor, gomokuResignReq)
}

// 功能：PlayerActor 邮箱内同步处理发起求和请求
func (gomokuService *GomokuService) HandleDrawOffer(playerActor *playeractor.PlayerActor, gomokuDrawOfferReq *clientpb.GomokuDrawOfferReq) {
	gomokuService.gomokuManager.HandleDrawOffer(playerActor, gomokuDrawOfferReq)
}

// 功能：PlayerActor 邮箱内同步处理回应求和请求
func (gomokuService *GomokuService) HandleDrawRespond(playerActor *playeractor.PlayerActor, gomokuDrawRespondReq *clientpb.GomokuDrawRespondReq) {
	gomokuService.gomokuManager.HandleDrawRespond(playerActor, gomokuDrawRespondReq)
}

// 功能：PlayerActor 邮箱内同步处理匹配成功通知
func (gomokuService *GomokuService) HandlePlayerMatchSuccess(playerActor *playeractor.PlayerActor, playerGomokuMatchSuccessAsk *rpcpb.PlayerGomokuMatchSuccessAsk) (*rpcpb.PlayerGomokuMatchSuccessAnswer, error) {
	return gomokuService.gomokuManager.HandlePlayerMatchSuccess(playerActor, playerGomokuMatchSuccessAsk)
}

// 功能：PlayerActor 邮箱内同步处理终局结算
func (gomokuService *GomokuService) HandlePlayerGomokuSettle(playerActor *playeractor.PlayerActor, playerGomokuSettleAsk *rpcpb.PlayerGomokuSettleAsk) (*rpcpb.PlayerGomokuSettleAnswer, error) {
	return gomokuService.gomokuManager.HandlePlayerGomokuSettle(playerActor, playerGomokuSettleAsk)
}
