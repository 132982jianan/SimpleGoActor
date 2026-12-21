package network

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
)

/*
WebSocket 连接生命周期事件处理接口（由 SessionService 自动按接口注入）
*/
type WSConnectionHandler interface {
	NotifySessionConnected(wsConn *WSConnection)
	NotifyClientMsg(sessionID int64, clientMsg *clientpb.ClientMsg)
	NotifySessionDisconnected(sessionID int64, reason string)
}

/*
Game 节点 WebSocket 长连接网关服务，实现统一 Lifecycle 接口
*/
type WSServerService struct {
	appConfig           *config.AppConfig   `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	wsConnectionHandler WSConnectionHandler `inject:""` //将底层 WebSocket 建连、收帧与断线事件桥接至 SessionService

	readTimeout  time.Duration      //连接读取超时时间
	writeTimeout time.Duration      //连接写入超时时间
	httpServer   *http.Server       //Go 标准库 HTTP 或 WebSocket 监听服务器实例
	upgrader     websocket.Upgrader //gorilla WebSocket HTTP 协议升级器配置
	sessionIDSeq atomic.Int64       //会话 ID 原子递增发号器
}

/*
功能: Name 返回服务名称
*/
func (wsServerService *WSServerService) Name() string {
	return "GameWSServerService"
}

/*
功能: Order 返回网关层启动优先级（最后启动、最先停止拒绝新连接）
*/
func (wsServerService *WSServerService) Order() int {
	return di.OrderGateway
}

/*
功能: Init 读取超时配置、初始化 WebSocket 升级器与 /ws 端点
*/
func (wsServerService *WSServerService) Init() error {
	globalCfg := config.Global()
	readTimeoutSec := int(globalCfg.WsReadTimeoutSec)
	if readTimeoutSec <= 0 {
		readTimeoutSec = 30
	}
	writeTimeoutSec := int(globalCfg.WsWriteTimeoutSec)
	if writeTimeoutSec <= 0 {
		writeTimeoutSec = 20
	}
	wsServerService.readTimeout = time.Duration(readTimeoutSec) * time.Second
	wsServerService.writeTimeout = time.Duration(writeTimeoutSec) * time.Second
	wsServerService.upgrader = websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin: func(_ *http.Request) bool {
			return true
		},
	}

	serveMux := http.NewServeMux()
	serveMux.HandleFunc("/ws", wsServerService.handleWSUpgrade)
	serveMux.HandleFunc("/health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(`{"status":"ok"}`))
	})

	wsServerService.httpServer = &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", wsServerService.appConfig.Node.ListenWSPort()),
		Handler:           serveMux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return nil
}

/*
功能: Start 启动 WebSocket 监听
*/
func (wsServerService *WSServerService) Start() error {
	slog.Info("game websocket server listening", "addr", wsServerService.httpServer.Addr, "path", "/ws")
	go func() {
		if err := wsServerService.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("game websocket server exited unexpectedly", "error", err)
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止接收新的 WebSocket 连接
*/
func (wsServerService *WSServerService) Stop() error {
	if wsServerService.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return wsServerService.httpServer.Shutdown(shutdownCtx)
}

/*
功能: handleWSUpgrade 将客户端 HTTP 请求升级为 WebSocket 长连接并拉起 Session 读循环
*/
func (wsServerService *WSServerService) handleWSUpgrade(writer http.ResponseWriter, request *http.Request) {
	rawConn, err := wsServerService.upgrader.Upgrade(writer, request, nil)
	if err != nil {
		slog.Warn("websocket upgrade failed", "remoteAddr", request.RemoteAddr, "error", err)
		return
	}

	sessionID := wsServerService.sessionIDSeq.Add(1)
	wsConn := NewWSConnection(sessionID, rawConn, wsServerService.readTimeout, wsServerService.writeTimeout)

	go wsServerService.serveConnection(wsConn)
}

/*
功能: serveConnection 循环读取单个客户端 WebSocket 帧，完成首帧密钥交换与后续密文解包分发
*/
func (wsServerService *WSServerService) serveConnection(wsConn *WSConnection) {
	if err := wsConn.PerformHandshake(); err != nil {
		slog.Warn("websocket RSA/AES handshake failed",
			"sessionId", wsConn.SessionID(),
			"remoteAddr", wsConn.RemoteAddr(),
			"error", err,
		)
		wsConn.Close()
		return
	}

	wsConn.StartWriteLoop()
	wsServerService.wsConnectionHandler.NotifySessionConnected(wsConn)

	disconnectReason := wsConn.ReadLoop(func(clientMsg *clientpb.ClientMsg) {
		wsServerService.wsConnectionHandler.NotifyClientMsg(wsConn.SessionID(), clientMsg)
	})

	wsServerService.wsConnectionHandler.NotifySessionDisconnected(wsConn.SessionID(), disconnectReason)
}
