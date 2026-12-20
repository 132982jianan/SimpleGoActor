package manager

import (
	"log/slog"

	roommgractor "simplegoactor/server/center/modules/gomokuroommgr/actor"
	"simplegoactor/server/center/modules/gomokuroommgr/model"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuRoomMgrManager 负责在 GomokuRoomMgrActor 邮箱内串行维护纯内存房间路由表
type GomokuRoomMgrManager struct{}

// 功能：在邮箱内登记双人房间路由（playerId <-> roomId）
func (gomokuRoomMgrManager *GomokuRoomMgrManager) HandleRoomMgrRegisterRoute(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
	roomMgrRegisterRouteAsk *rpcpb.RoomMgrRegisterRouteAsk,
) (*rpcpb.RoomMgrRegisterRouteAnswer, error) {
	gomokuRoomMgrActor.State.EnsureInitialized()

	roomRoute := &model.RoomRoute{
		RoomID:     roomMgrRegisterRouteAsk.GetRoomId(),
		RoomNodeID: roomMgrRegisterRouteAsk.GetRoomNodeId(),
	}
	playerIDs := []int64{roomMgrRegisterRouteAsk.GetBlackPlayerId(), roomMgrRegisterRouteAsk.GetWhitePlayerId()}
	for _, playerID := range playerIDs {
		if playerID > 0 {
			gomokuRoomMgrActor.State.PlayerID2RoomRouteMap[playerID] = roomRoute
		}
	}
	gomokuRoomMgrActor.State.RoomID2PlayersMap[roomMgrRegisterRouteAsk.GetRoomId()] = playerIDs

	slog.Info("gomoku room route registered",
		"roomId", roomMgrRegisterRouteAsk.GetRoomId(),
		"roomNodeId", roomMgrRegisterRouteAsk.GetRoomNodeId(),
		"blackPlayerId", roomMgrRegisterRouteAsk.GetBlackPlayerId(),
		"whitePlayerId", roomMgrRegisterRouteAsk.GetWhitePlayerId(),
	)
	return &rpcpb.RoomMgrRegisterRouteAnswer{Registered: true}, nil
}

// 功能：在邮箱内查询指定玩家当前是否存在未结束的房间路由
func (gomokuRoomMgrManager *GomokuRoomMgrManager) HandleRoomMgrQueryRoute(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
	centerGomokuQueryRouteAsk *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	gomokuRoomMgrActor.State.EnsureInitialized()

	roomRoute, exists := gomokuRoomMgrActor.State.PlayerID2RoomRouteMap[centerGomokuQueryRouteAsk.GetPlayerId()]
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
func (gomokuRoomMgrManager *GomokuRoomMgrManager) HandleRoomMgrRemoveRoute(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
	centerGomokuRemoveRouteAsk *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	gomokuRoomMgrActor.State.EnsureInitialized()

	playerIDs, exists := gomokuRoomMgrActor.State.RoomID2PlayersMap[centerGomokuRemoveRouteAsk.GetRoomId()]
	if !exists {
		return &rpcpb.CenterGomokuRemoveRouteAnswer{Removed: false}, nil
	}
	for _, playerID := range playerIDs {
		if currentRoute, ok := gomokuRoomMgrActor.State.PlayerID2RoomRouteMap[playerID]; ok && currentRoute.RoomID == centerGomokuRemoveRouteAsk.GetRoomId() {
			delete(gomokuRoomMgrActor.State.PlayerID2RoomRouteMap, playerID)
		}
	}
	delete(gomokuRoomMgrActor.State.RoomID2PlayersMap, centerGomokuRemoveRouteAsk.GetRoomId())

	slog.Info("gomoku room route removed", "roomId", centerGomokuRemoveRouteAsk.GetRoomId())
	return &rpcpb.CenterGomokuRemoveRouteAnswer{Removed: true}, nil
}

// 功能：停服时关闭路由管理单例 Actor
func (gomokuRoomMgrManager *GomokuRoomMgrManager) HandleRoomMgrShutdown(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	gomokuRoomMgrActor.Close()
	return &rpcpb.CenterActorShutdownAnswer{}, nil
}
