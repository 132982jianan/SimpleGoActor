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

	"simplegoactor/server/common/proto/clientpb"
)

// WSConnectionHooks WebSocket 生命周期回调接口，用于与 SessionService 解耦衔接
type WSConnectionHooks struct {
	OnHandshakeDone func(wsConn *WSConnection)
	OnClientMsg     func(sessionID int64, clientMsg *clientpb.ClientMsg)
	OnDisconnected  func(sessionID int64, reason string)
}

// WSServerService Game 节点 WebSocket 长连接网关服务，实现统一 Lifecycle 接口
type WSServerService struct {
	listenPort   int32
	readTimeout  time.Duration
	writeTimeout time.Duration
	hooks        WSConnectionHooks

	httpServer   *http.Server
	upgrader     websocket.Upgrader
	sessionIDSeq atomic.Int64
}

// NewWSServerService 创建 WebSocket 长连接网关服务
func NewWSServerService(
	listenPort int32,
	readTimeoutSec int,
	writeTimeoutSec int,
	hooks WSConnectionHooks,
) *WSServerService {
	if readTimeoutSec <= 0 {
		readTimeoutSec = 30
	}
	if writeTimeoutSec <= 0 {
		writeTimeoutSec = 20
	}
	return &WSServerService{
		listenPort:   listenPort,
		readTimeout:  time.Duration(readTimeoutSec) * time.Second,
		writeTimeout: time.Duration(writeTimeoutSec) * time.Second,
		hooks:        hooks,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(_ *http.Request) bool {
				return true
			},
		},
	}
}

// Name 返回服务名称
func (wsServer *WSServerService) Name() string {
	return "GameWSServerService"
}

// Init 初始化 HTTP 路由与 /ws 端点
func (wsServer *WSServerService) Init(_ context.Context) error {
	serveMux := http.NewServeMux()
	serveMux.HandleFunc("/ws", wsServer.handleWSUpgrade)
	serveMux.HandleFunc("/health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(`{"status":"ok"}`))
	})

	wsServer.httpServer = &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", wsServer.listenPort),
		Handler:           serveMux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return nil
}

// Start 启动 WebSocket 监听
func (wsServer *WSServerService) Start(_ context.Context) error {
	slog.Info("game websocket server listening", "addr", wsServer.httpServer.Addr, "path", "/ws")
	go func() {
		if err := wsServer.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("game websocket server exited unexpectedly", "error", err)
		}
	}()
	return nil
}

// Stop 优雅停止接收新的 WebSocket 连接
func (wsServer *WSServerService) Stop(ctx context.Context) error {
	if wsServer.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return wsServer.httpServer.Shutdown(shutdownCtx)
}

func (wsServer *WSServerService) handleWSUpgrade(writer http.ResponseWriter, request *http.Request) {
	rawConn, err := wsServer.upgrader.Upgrade(writer, request, nil)
	if err != nil {
		slog.Warn("websocket upgrade failed", "remoteAddr", request.RemoteAddr, "error", err)
		return
	}

	sessionID := wsServer.sessionIDSeq.Add(1)
	wsConn := NewWSConnection(sessionID, rawConn, wsServer.readTimeout, wsServer.writeTimeout)

	go wsServer.serveConnection(wsConn)
}

func (wsServer *WSServerService) serveConnection(wsConn *WSConnection) {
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
	if wsServer.hooks.OnHandshakeDone != nil {
		wsServer.hooks.OnHandshakeDone(wsConn)
	}

	disconnectReason := wsConn.ReadLoop(func(clientMsg *clientpb.ClientMsg) {
		if wsServer.hooks.OnClientMsg != nil {
			wsServer.hooks.OnClientMsg(wsConn.SessionID(), clientMsg)
		}
	})

	if wsServer.hooks.OnDisconnected != nil {
		wsServer.hooks.OnDisconnected(wsConn.SessionID(), disconnectReason)
	}
}
