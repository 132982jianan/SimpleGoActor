package gomoku

import (
	"errors"

	"simplegoactor/server/common/actor"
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
) *GomokuRoomService {
	return &GomokuRoomService{
		actorManager: actorManager,
		roomManager:  manager.NewGomokuRoomManager(),
	}
}

// Name 返回服务名称
func (roomService *GomokuRoomService) Name() string {
	return "GomokuRoomService"
}

// Init 无阻塞初始化
func (roomService *GomokuRoomService) Init() error {
	return nil
}

// Start 对局房间服务就绪
func (roomService *GomokuRoomService) Start() error {
	return nil
}

// Stop 优雅关闭全部活跃对局房间 Actor
func (roomService *GomokuRoomService) Stop() error {
	return actor.FinalizeProto[roomactor.GomokuRoomActorID](
		roomService.actorManager,
		&rpcpb.RoomShutdownAsk{},
	)
}

// 功能：向房间 Actor 投递创建对局房间请求
func (roomService *GomokuRoomService) RequestCreateRoom(
	ask *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return actor.CallProto[*rpcpb.RoomCreateGomokuAnswer](
		roomService.actorManager,
		roomactor.GomokuRoomActorID{RoomID: ask.GetRoomId()},
		ask,
	)
}

// 功能：向房间 Actor 投递玩家断线重连请求
func (roomService *GomokuRoomService) RequestPlayerReconnect(
	ask *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerReconnectAnswer](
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
	ask *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerOfflineAnswer](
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
	ask *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerMoveAnswer](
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
	ask *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerResignAnswer](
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
	ask *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerDrawOfferAnswer](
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
	ask *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerDrawRespondAnswer](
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
func (roomService *GomokuRoomService) HandleRoomCreate(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomCreateGomokuAsk) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return roomService.roomManager.HandleRoomCreate(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理落子
func (roomService *GomokuRoomService) HandleRoomMove(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerMoveAsk) (*rpcpb.RoomPlayerMoveAnswer, error) {
	return roomService.roomManager.HandleRoomMove(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理认输
func (roomService *GomokuRoomService) HandleRoomResign(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerResignAsk) (*rpcpb.RoomPlayerResignAnswer, error) {
	return roomService.roomManager.HandleRoomResign(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理发起求和
func (roomService *GomokuRoomService) HandleRoomDrawOffer(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerDrawOfferAsk) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	return roomService.roomManager.HandleRoomDrawOffer(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理回应求和
func (roomService *GomokuRoomService) HandleRoomDrawRespond(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerDrawRespondAsk) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	return roomService.roomManager.HandleRoomDrawRespond(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理玩家断线
func (roomService *GomokuRoomService) HandleRoomPlayerOffline(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerOfflineAsk) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	return roomService.roomManager.HandleRoomPlayerOffline(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理玩家重连
func (roomService *GomokuRoomService) HandleRoomPlayerReconnect(roomActor *roomactor.GomokuRoomActor, ask *rpcpb.RoomPlayerReconnectAsk) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	return roomService.roomManager.HandleRoomPlayerReconnect(roomActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (roomService *GomokuRoomService) HandleRoomShutdown(roomActor *roomactor.GomokuRoomActor) (*rpcpb.RoomShutdownAnswer, error) {
	return roomService.roomManager.HandleRoomShutdown(roomActor)
}
