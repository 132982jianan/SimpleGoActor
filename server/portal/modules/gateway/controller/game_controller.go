package controller

import (
	"encoding/json"
	"net/http"

	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/rpc"
)

type gameGatewayResp struct {
	IP   string `json:"ip"`
	Port int32  `json:"port"`
}

type errorResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// GameController Portal 对外 HTTP 控制器，负责健康检查与轮询分配可用 Game 节点
type GameController struct {
	cluster *rpc.Cluster
}

// NewGameController 创建 Portal HTTP 控制器
func NewGameController(cluster *rpc.Cluster) *GameController {
	return &GameController{cluster: cluster}
}

// RegisterRoutes 注册 Portal HTTP 路由
func (gameController *GameController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("/game", gameController.withCORS(gameController.handleGetGame))
	serveMux.HandleFunc("/health", gameController.withCORS(gameController.handleHealth))
}

func (gameController *GameController) withCORS(nextHandler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if request.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		nextHandler(writer, request)
	}
}

func (gameController *GameController) handleHealth(writer http.ResponseWriter, _ *http.Request) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	clusterReady := gameController.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindCenter, etcd.NodeKindRoom)
	_ = json.NewEncoder(writer).Encode(map[string]any{
		"status":  "ok",
		"cluster": clusterReady,
	})
}

func (gameController *GameController) handleGetGame(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	if request.Method != http.MethodGet {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(writer).Encode(errorResp{
			Code:    http.StatusMethodNotAllowed,
			Message: "仅支持 GET 请求",
		})
		return
	}

	if !gameController.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindCenter, etcd.NodeKindRoom) {
		writer.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(writer).Encode(errorResp{
			Code:    http.StatusServiceUnavailable,
			Message: "集群尚未就绪（Game/Center/Room 需全部在线）",
		})
		return
	}

	gameNode, err := gameController.cluster.PickHealthyNode(etcd.NodeKindGame)
	if err != nil {
		writer.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(writer).Encode(errorResp{
			Code:    http.StatusServiceUnavailable,
			Message: "当前无可用 Game 节点",
		})
		return
	}

	_ = json.NewEncoder(writer).Encode(gameGatewayResp{
		IP:   gameNode.PublicIP,
		Port: gameNode.PublicWSPort,
	})
}
