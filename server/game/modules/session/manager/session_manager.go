package manager

import (
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/network"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
会话上游事件监听接口（由 AccountService / PlayerService 协调实现）
*/
type SessionEventListener interface {
	CallAccountActorSessionClosed(sessionID int64, account string, playerID int64)
	PostPlayerActorClientMsg(playerID int64, sessionID int64, msgID int32, seq int32, body []byte)
}

/*
负责在 SessionActor 邮箱内串行管理连接状态与协议路由
*/
type SessionManager struct {
	clientMsgDispatcher  *network.ClientMsgDispatcher `inject:""` //按客户端上行 MsgId 路由并反射调用对应协议 Handler
	sessionEventListener SessionEventListener         `inject:""` //监听会话认证后业务消息与断线事件并通知账号和玩家领域
}

/*
功能: HandleSessionConnected 握手完成初始化 SessionActor，并注册 OnClose 断开联动清理钩子
*/
func (sessionManager *SessionManager) HandleSessionConnected(
	sessionActor *sessionactor.SessionActor,
	sessionConnectedAsk *rpcpb.SessionConnectedAsk,
) (*rpcpb.SessionConnectedAnswer, error) {
	// 1. 初始化会话 ID 与远端地址状态
	sessionActor.State.SessionID = sessionConnectedAsk.GetSessionId()
	sessionActor.State.RemoteAddr = sessionConnectedAsk.GetRemoteAddr()

	// 2. 注册 OnClose 清理钩子：关闭底层连接并联动通知账号/玩家领域下线
	sessionActor.OnClose(func() {
		if sessionActor.State.ConnWriter != nil {
			sessionActor.State.ConnWriter.Close()
		}
		if (sessionActor.State.Account != "" || sessionActor.State.PlayerID > 0) && sessionManager.sessionEventListener != nil {
			sessionManager.sessionEventListener.CallAccountActorSessionClosed(
				sessionActor.State.SessionID,
				sessionActor.State.Account,
				sessionActor.State.PlayerID,
			)
		}
	})

	// 3. 记录建连日志并返回初始化成功
	slog.Info("session connected after rsa/aes handshake",
		"sessionId", sessionActor.State.SessionID,
		"remoteAddr", sessionActor.State.RemoteAddr,
	)
	return &rpcpb.SessionConnectedAnswer{Ok: true}, nil
}

/*
功能: HandleSessionClientMsg 处理客户端上行消息（HeartReq/PlayerLoginReq 由 SessionActor 直接处理，其余已登录业务请求直投 PlayerActor）
*/
func (sessionManager *SessionManager) HandleSessionClientMsg(
	sessionActor *sessionactor.SessionActor,
	sessionRecvClientMsgAsk *rpcpb.SessionRecvClientMsgAsk,
) (*rpcpb.SessionRecvClientMsgAnswer, error) {
	// 1. 优先尝试在 Session 级分发器中直接处理心跳、登录等会话级协议
	messageID := clientpb.MsgId(sessionRecvClientMsgAsk.GetMsgId())
	if network.Dispatch(sessionManager.clientMsgDispatcher, sessionActor, messageID, sessionRecvClientMsgAsk.GetBody()) {
		return &rpcpb.SessionRecvClientMsgAnswer{Ok: true}, nil
	}

	// 2. 校验会话已完成登录认证，拒绝未登录连接的业务上行请求
	if sessionActor.State.PlayerID <= 0 {
		slog.Warn("reject client request before player login",
			"sessionId", sessionActor.State.SessionID,
			"msgId", messageID.String(),
		)
		return &rpcpb.SessionRecvClientMsgAnswer{Ok: false}, nil
	}
	// 3. 将已认证玩家的业务消息转发至 PlayerActor 邮箱处理
	if sessionManager.sessionEventListener != nil {
		sessionManager.sessionEventListener.PostPlayerActorClientMsg(
			sessionActor.State.PlayerID,
			sessionActor.State.SessionID,
			sessionRecvClientMsgAsk.GetMsgId(),
			sessionRecvClientMsgAsk.GetSeq(),
			sessionRecvClientMsgAsk.GetBody(),
		)
	}
	return &rpcpb.SessionRecvClientMsgAnswer{Ok: true}, nil
}

/*
功能: SendProtoDirect 在当前 SessionActor 协程内直接序列化并向客户端连接写出 Protobuf 消息
*/
func (sessionManager *SessionManager) SendProtoDirect(
	sessionActor *sessionactor.SessionActor,
	messageID clientpb.MsgId,
	protoMessage proto.Message,
) {
	// 1. 校验会话写句柄与消息体非空并序列化 Protobuf 字节
	if sessionActor == nil || sessionActor.State.ConnWriter == nil || protoMessage == nil {
		return
	}
	bodyBytes, err := proto.Marshal(protoMessage)
	if err != nil {
		slog.Error("marshal direct session proto failed",
			"sessionId", sessionActor.State.SessionID,
			"msgId", messageID.String(),
			"error", err,
		)
		return
	}
	// 2. 通过底层连接加密写出客户端消息帧
	if err := sessionActor.State.ConnWriter.SendClientMsg(int32(messageID), 0, bodyBytes); err != nil {
		slog.Debug("session direct send client msg failed",
			"sessionId", sessionActor.State.SessionID,
			"msgId", messageID.String(),
			"error", err,
		)
	}
}

/*
功能: HandleHeartBeat 在 SessionActor 邮箱内直接处理客户端心跳并回复服务端分布式逻辑时间
*/
func (sessionManager *SessionManager) HandleHeartBeat(sessionActor *sessionactor.SessionActor) {
	if sessionActor.State.ConnWriter == nil {
		return
	}
	bodyBytes, err := proto.Marshal(&clientpb.HeartResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		ServerTime: clock.NowMillis(),
	})
	if err != nil {
		return
	}
	_ = sessionActor.State.ConnWriter.SendClientMsg(int32(clientpb.MsgId_HEART_RESP), 0, bodyBytes)
}

/*
功能: HandleSessionSendMsg 向当前客户端连接发送响应或推送消息
*/
func (sessionManager *SessionManager) HandleSessionSendMsg(
	sessionActor *sessionactor.SessionActor,
	sessionSendMsgAsk *rpcpb.SessionSendMsgAsk,
) (*rpcpb.SessionSendMsgAnswer, error) {
	// 1. 校验底层连接写句柄可用
	if sessionActor.State.ConnWriter == nil {
		return &rpcpb.SessionSendMsgAnswer{Ok: false}, nil
	}
	// 2. 写出编码后的客户端协议帧并返回发送结果
	if err := sessionActor.State.ConnWriter.SendClientMsg(sessionSendMsgAsk.GetMsgId(), sessionSendMsgAsk.GetSeq(), sessionSendMsgAsk.GetBody()); err != nil {
		slog.Debug("session send client msg failed",
			"sessionId", sessionActor.State.SessionID,
			"msgId", sessionSendMsgAsk.GetMsgId(),
			"error", err,
		)
		return &rpcpb.SessionSendMsgAnswer{Ok: false}, nil
	}
	return &rpcpb.SessionSendMsgAnswer{Ok: true}, nil
}

/*
功能: HandleSessionForceClose 推送账号被踢/切服/登出消息并主动关闭连接与 SessionActor
*/
func (sessionManager *SessionManager) HandleSessionForceClose(
	sessionActor *sessionactor.SessionActor,
	sessionForceCloseAsk *rpcpb.SessionForceCloseAsk,
) (*rpcpb.SessionForceCloseAnswer, error) {
	sessionManager.sendKickedPushAndClose(sessionActor, clientpb.LogoutReason(sessionForceCloseAsk.GetLogoutReason()), sessionForceCloseAsk.GetMessage())
	return &rpcpb.SessionForceCloseAnswer{Ok: true}, nil
}

/*
功能: HandleSessionDisconnected 处理底层网络连接断开并关闭 SessionActor
*/
func (sessionManager *SessionManager) HandleSessionDisconnected(
	sessionActor *sessionactor.SessionActor,
	sessionDisconnectedAsk *rpcpb.SessionDisconnectedAsk,
) (*rpcpb.SessionDisconnectedAnswer, error) {
	slog.Info("session disconnected",
		"sessionId", sessionActor.State.SessionID,
		"account", sessionActor.State.Account,
		"playerId", sessionActor.State.PlayerID,
		"reason", sessionDisconnectedAsk.GetReason(),
	)
	sessionActor.Close()
	return &rpcpb.SessionDisconnectedAnswer{Ok: true}, nil
}

/*
功能: HandleSessionShutdown 停服时向客户端推送维护通知并优雅关闭会话
*/
func (sessionManager *SessionManager) HandleSessionShutdown(
	sessionActor *sessionactor.SessionActor,
) (*rpcpb.SessionShutdownAnswer, error) {
	sessionManager.sendKickedPushAndClose(sessionActor, clientpb.LogoutReason_LOGOUT_SERVER_SHUTDOWN, "服务器停服维护，请稍后重连")
	return &rpcpb.SessionShutdownAnswer{Ok: true}, nil
}

/*
功能: sendKickedPushAndClose 向客户端下发顶号踢下线推送并延迟关闭 WebSocket 连接
*/
func (sessionManager *SessionManager) sendKickedPushAndClose(
	sessionActor *sessionactor.SessionActor,
	reason clientpb.LogoutReason,
	message string,
) {
	// 1. 若连接仍存在且非切服重定向原因，则先下发踢下线推送并短暂等待缓冲冲刷后关闭连接
	if sessionActor.State.ConnWriter != nil {
		if reason != clientpb.LogoutReason_LOGOUT_SERVER_TRANSFER {
			bodyBytes, err := proto.Marshal(&clientpb.AccountKickedPush{
				Reason:  reason,
				Message: message,
			})
			if err == nil {
				_ = sessionActor.State.ConnWriter.SendClientMsg(int32(clientpb.MsgId_ACCOUNT_KICKED_PUSH), 0, bodyBytes)
			}
		}
		// 留出极短窗口让单写 goroutine 将末尾帧冲刷给客户端
		time.Sleep(50 * time.Millisecond)
		sessionActor.State.ConnWriter.Close()
	}
	// 2. 关闭 SessionActor 结束会话生命周期
	sessionActor.Close()
}
