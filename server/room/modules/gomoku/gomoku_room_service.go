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
	roomManager *manager.GomokuRoomManager `inject:""`
}

// Name 返回服务名称
func (gomokuRoomService *GomokuRoomService) Name() string {
	return "GomokuRoomService"
}

// Init 无阻塞初始化
func (gomokuRoomService *GomokuRoomService) Init() error {
	return nil
}

// Start 对局房间服务就绪
func (gomokuRoomService *GomokuRoomService) Start() error {
	return nil
}

// Stop 优雅关闭全部活跃对局房间 Actor
func (gomokuRoomService *GomokuRoomService) Stop() error {
	return actor.FinalizeProto[roomactor.GomokuRoomActorID](
		&rpcpb.RoomShutdownAsk{},
	)
}

// 功能：向房间 Actor 投递创建对局房间请求
func (gomokuRoomService *GomokuRoomService) RequestCreateRoom(
	roomCreateGomokuAsk *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return actor.CallProto[*rpcpb.RoomCreateGomokuAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomCreateGomokuAsk.GetRoomId()},
		roomCreateGomokuAsk,
	)
}

// 功能：向房间 Actor 投递玩家断线重连请求
func (gomokuRoomService *GomokuRoomService) RequestPlayerReconnect(
	roomPlayerReconnectAsk *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerReconnectAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomPlayerReconnectAsk.GetRoomId()},
		roomPlayerReconnectAsk,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家断线离线通知
func (gomokuRoomService *GomokuRoomService) RequestPlayerOffline(
	roomPlayerOfflineAsk *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerOfflineAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomPlayerOfflineAsk.GetRoomId()},
		roomPlayerOfflineAsk,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerOfflineAnswer{Ok: false}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家落子请求
func (gomokuRoomService *GomokuRoomService) RequestPlayerMove(
	roomPlayerMoveAsk *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerMoveAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomPlayerMoveAsk.GetRoomId()},
		roomPlayerMoveAsk,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerMoveAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家认输请求
func (gomokuRoomService *GomokuRoomService) RequestPlayerResign(
	roomPlayerResignAsk *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerResignAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomPlayerResignAsk.GetRoomId()},
		roomPlayerResignAsk,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家发起求和请求
func (gomokuRoomService *GomokuRoomService) RequestPlayerDrawOffer(
	roomPlayerDrawOfferAsk *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerDrawOfferAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomPlayerDrawOfferAsk.GetRoomId()},
		roomPlayerDrawOfferAsk,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：向房间 Actor 投递玩家回应求和请求
func (gomokuRoomService *GomokuRoomService) RequestPlayerDrawRespond(
	roomPlayerDrawRespondAsk *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	answer, err := actor.CallProto[*rpcpb.RoomPlayerDrawRespondAnswer](
		roomactor.GomokuRoomActorID{RoomID: roomPlayerDrawRespondAsk.GetRoomId()},
		roomPlayerDrawRespondAsk,
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	return answer, err
}

// 功能：Actor 邮箱内同步处理建房
func (gomokuRoomService *GomokuRoomService) HandleRoomCreate(gomokuRoomActor *roomactor.GomokuRoomActor, roomCreateGomokuAsk *rpcpb.RoomCreateGomokuAsk) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomCreate(gomokuRoomActor, roomCreateGomokuAsk)
}

// 功能：Actor 邮箱内同步处理落子
func (gomokuRoomService *GomokuRoomService) HandleRoomMove(gomokuRoomActor *roomactor.GomokuRoomActor, roomPlayerMoveAsk *rpcpb.RoomPlayerMoveAsk) (*rpcpb.RoomPlayerMoveAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomMove(gomokuRoomActor, roomPlayerMoveAsk)
}

// 功能：Actor 邮箱内同步处理认输
func (gomokuRoomService *GomokuRoomService) HandleRoomResign(gomokuRoomActor *roomactor.GomokuRoomActor, roomPlayerResignAsk *rpcpb.RoomPlayerResignAsk) (*rpcpb.RoomPlayerResignAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomResign(gomokuRoomActor, roomPlayerResignAsk)
}

// 功能：Actor 邮箱内同步处理发起求和
func (gomokuRoomService *GomokuRoomService) HandleRoomDrawOffer(gomokuRoomActor *roomactor.GomokuRoomActor, roomPlayerDrawOfferAsk *rpcpb.RoomPlayerDrawOfferAsk) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomDrawOffer(gomokuRoomActor, roomPlayerDrawOfferAsk)
}

// 功能：Actor 邮箱内同步处理回应求和
func (gomokuRoomService *GomokuRoomService) HandleRoomDrawRespond(gomokuRoomActor *roomactor.GomokuRoomActor, roomPlayerDrawRespondAsk *rpcpb.RoomPlayerDrawRespondAsk) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomDrawRespond(gomokuRoomActor, roomPlayerDrawRespondAsk)
}

// 功能：Actor 邮箱内同步处理玩家断线
func (gomokuRoomService *GomokuRoomService) HandleRoomPlayerOffline(gomokuRoomActor *roomactor.GomokuRoomActor, roomPlayerOfflineAsk *rpcpb.RoomPlayerOfflineAsk) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomPlayerOffline(gomokuRoomActor, roomPlayerOfflineAsk)
}

// 功能：Actor 邮箱内同步处理玩家重连
func (gomokuRoomService *GomokuRoomService) HandleRoomPlayerReconnect(gomokuRoomActor *roomactor.GomokuRoomActor, roomPlayerReconnectAsk *rpcpb.RoomPlayerReconnectAsk) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomPlayerReconnect(gomokuRoomActor, roomPlayerReconnectAsk)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (gomokuRoomService *GomokuRoomService) HandleRoomShutdown(gomokuRoomActor *roomactor.GomokuRoomActor) (*rpcpb.RoomShutdownAnswer, error) {
	return gomokuRoomService.roomManager.HandleRoomShutdown(gomokuRoomActor)
}
