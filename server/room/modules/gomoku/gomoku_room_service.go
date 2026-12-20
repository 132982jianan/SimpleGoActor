package gomoku

import (
	"context"
	"errors"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	roomactor "simplegoactor/server/room/modules/gomoku/actor"
	"simplegoactor/server/room/modules/gomoku/manager"
)

// GomokuRoomService 五子棋对局房间领域对外唯一服务入口
type GomokuRoomService struct {
	actorManager *actor.ActorManager
	roomManager  *manager.GomokuRoomManager
}

// NewGomokuRoomService 创建五子棋对局房间领域服务
func NewGomokuRoomService(
	actorManager *actor.ActorManager,
	gomokuConfig config.GomokuConfig,
	playerRepo *db.PlayerRepository,
) *GomokuRoomService {
	return &GomokuRoomService{
		actorManager: actorManager,
		roomManager:  manager.NewGomokuRoomManager(gomokuConfig, playerRepo),
	}
}

// Name 返回服务名称
func (roomService *GomokuRoomService) Name() string {
	return "GomokuRoomService"
}

// Init 无阻塞初始化
func (roomService *GomokuRoomService) Init(_ context.Context) error {
	return nil
}

// Start 对局房间服务就绪
func (roomService *GomokuRoomService) Start(_ context.Context) error {
	return nil
}

// Stop 优雅关闭全部活跃对局房间 Actor
func (roomService *GomokuRoomService) Stop(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return actor.FinalizeProto[roomactor.GomokuRoomActorID](
		stopCtx,
		roomService.actorManager,
		&rpcpb.RoomShutdownAsk{},
	)
}

// 功能：向房间 Actor 投递创建对局房间请求
func (roomService *GomokuRoomService) RequestCreateRoom(
	ctx context.Context,
	ask *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return actor.CallProto[*rpcpb.RoomCreateGomokuAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
}

// 功能：向房间 Actor 投递玩家断线重连请求
func (roomService *GomokuRoomService) RequestPlayerReconnect(
	ctx context.Context,
	ask *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerReconnectAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家断线离线通知
func (roomService *GomokuRoomService) RequestPlayerOffline(
	ctx context.Context,
	ask *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerOfflineAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerOfflineAnswer{Ok: false}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家落子请求
func (roomService *GomokuRoomService) RequestPlayerMove(
	ctx context.Context,
	ask *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerMoveAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerMoveAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家认输请求
func (roomService *GomokuRoomService) RequestPlayerResign(
	ctx context.Context,
	ask *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerResignAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家发起求和请求
func (roomService *GomokuRoomService) RequestPlayerDrawOffer(
	ctx context.Context,
	ask *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerDrawOfferAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家回应求和请求
func (roomService *GomokuRoomService) RequestPlayerDrawRespond(
	ctx context.Context,
	ask *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerDrawRespondAnswer](
		ctx,
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：Actor 邮箱内同步处理建房
func (roomService *GomokuRoomService) HandleRoomCreate(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomCreateGomokuAsk) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return roomService.roomManager.HandleRoomCreate(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理落子
func (roomService *GomokuRoomService) HandleRoomMove(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerMoveAsk) (*rpcpb.RoomPlayerMoveAnswer, error) {
	return roomService.roomManager.HandleRoomMove(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理认输
func (roomService *GomokuRoomService) HandleRoomResign(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerResignAsk) (*rpcpb.RoomPlayerResignAnswer, error) {
	return roomService.roomManager.HandleRoomResign(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理发起求和
func (roomService *GomokuRoomService) HandleRoomDrawOffer(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerDrawOfferAsk) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	return roomService.roomManager.HandleRoomDrawOffer(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理回应求和
func (roomService *GomokuRoomService) HandleRoomDrawRespond(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerDrawRespondAsk) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	return roomService.roomManager.HandleRoomDrawRespond(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理玩家断线
func (roomService *GomokuRoomService) HandleRoomPlayerOffline(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerOfflineAsk) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	return roomService.roomManager.HandleRoomPlayerOffline(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理玩家重连
func (roomService *GomokuRoomService) HandleRoomPlayerReconnect(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerReconnectAsk) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	return roomService.roomManager.HandleRoomPlayerReconnect(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (roomService *GomokuRoomService) HandleRoomShutdown(_ context.Context, roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomShutdownAsk) (*rpcpb.ActorAnswer, error) {
	return roomService.roomManager.HandleRoomShutdown(roomActor, ask)
}
