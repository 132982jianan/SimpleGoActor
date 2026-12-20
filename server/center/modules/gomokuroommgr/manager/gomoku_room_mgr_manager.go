package manager

import (
	"log/slog"

	roommgractor "simplegoactor/server/center/modules/gomokuroommgr/actor"
	"simplegoactor/server/center/modules/gomokuroommgr/model"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuRoomMgrManager 负责在 GomokuRoomMgrActor 邮箱内串行维护纯内存房间路由表
type GomokuRoomMgrManager struct{}

// NewGomokuRoomMgrManager 创建五子棋房间路由管理器
func NewGomokuRoomMgrManager() *GomokuRoomMgrManager {
	return &GomokuRoomMgrManager{}
}

// 功能：在邮箱内登记双人房间路由（playerId <-> roomId）
func (roomMgrManager *GomokuRoomMgrManager) HandleRoomMgrRegisterRoute(
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.RoomMgrRegisterRouteAsk,
) (*rpcpb.RoomMgrRegisterRouteAnswer, error) {
	roomMgrActor.State.EnsureInitialized()

	roomRoute := &model.RoomRoute{
		RoomID:     ask.GetRoomId(),
		RoomNodeID: ask.GetRoomNodeId(),
	}
	playerIDs := []int64{ask.GetBlackPlayerId(), ask.GetWhitePlayerId()}
	for _, playerID := range playerIDs {
		if playerID > 0 {
			roomMgrActor.State.PlayerID2RoomRouteMap[playerID] = roomRoute
		}
	}
	roomMgrActor.State.RoomID2PlayersMap[ask.GetRoomId()] = playerIDs

	slog.Info("gomoku room route registered",
		"roomId", ask.GetRoomId(),
		"roomNodeId", ask.GetRoomNodeId(),
		"blackPlayerId", ask.GetBlackPlayerId(),
		"whitePlayerId", ask.GetWhitePlayerId(),
	)
	return &rpcpb.RoomMgrRegisterRouteAnswer{Registered: true}, nil
}

// 功能：在邮箱内查询指定玩家当前是否存在未结束的房间路由
func (roomMgrManager *GomokuRoomMgrManager) HandleRoomMgrQueryRoute(
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	roomMgrActor.State.EnsureInitialized()

	roomRoute, exists := roomMgrActor.State.PlayerID2RoomRouteMap[ask.GetPlayerId()]
	if !exists || roomRoute == nil {
		return &rpcpb.CenterGomokuQueryRouteAnswer{InRoom: false}, nil
	}
	return &rpcpb.CenterGomokuQueryRouteAnswer{
		InRoom:     true,
		RoomId:     roomRoute.RoomID,
		RoomNodeId: roomRoute.RoomNodeID,
	}, nil
}

// 功能：在邮箱内销毁已终局房间的双向路由记录
func (roomMgrManager *GomokuRoomMgrManager) HandleRoomMgrRemoveRoute(
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	roomMgrActor.State.EnsureInitialized()

	playerIDs, exists := roomMgrActor.State.RoomID2PlayersMap[ask.GetRoomId()]
	if !exists {
		return &rpcpb.CenterGomokuRemoveRouteAnswer{Removed: false}, nil
	}
	for _, playerID := range playerIDs {
		if currentRoute, ok := roomMgrActor.State.PlayerID2RoomRouteMap[playerID]; ok && currentRoute.RoomID == ask.GetRoomId() {
			delete(roomMgrActor.State.PlayerID2RoomRouteMap, playerID)
		}
	}
	delete(roomMgrActor.State.RoomID2PlayersMap, ask.GetRoomId())

	slog.Info("gomoku room route removed", "roomId", ask.GetRoomId())
	return &rpcpb.CenterGomokuRemoveRouteAnswer{Removed: true}, nil
}

// 功能：停服时关闭路由管理单例 Actor
func (roomMgrManager *GomokuRoomMgrManager) HandleRoomMgrShutdown(
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	_ *rpcpb.CenterActorShutdownAsk,
) (*rpcpb.ActorAnswer, error) {
	roomMgrActor.Close()
	return &rpcpb.ActorAnswer{}, nil
}
