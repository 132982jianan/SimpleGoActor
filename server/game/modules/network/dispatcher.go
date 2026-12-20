package network

import (
	"fmt"
	"log/slog"
	"reflect"
	"sync"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
	accountactor "simplegoactor/server/game/modules/account/actor"
	playeractor "simplegoactor/server/game/modules/player/actor"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

type targetActorKind int

const (
	targetKindSession targetActorKind = iota + 1
	targetKindAccount
	targetKindPlayer
)

type clientHandlerEntry struct {
	targetKind targetActorKind
	msgID      clientpb.MsgId
	invoke     func(targetActorAny any, body []byte)
}

var defaultDispatcher = newClientMsgDispatcher()

// DefaultDispatcher 返回 Game 节点全局唯一的客户端协议分发器单例
func DefaultDispatcher() *ClientMsgDispatcher {
	return defaultDispatcher
}

// ClientMsgDispatcher 客户端协议自动反序列化与目标 Actor 邮箱路由分发器
// 严格对齐 Kotlin AbsPlayerRequestHandler<TargetActor, TargetReq> 设计：
// 每个 msg_xxx_handler.go 在 init() 中调用 network.RegisterClientRequest(msgID, handler) 自注册，
// 处理器仅需关注 (actor, req) 两个业务参数，无需透传 context 或 seq。
type ClientMsgDispatcher struct {
	mu             sync.RWMutex
	msgID2EntryMap map[clientpb.MsgId]*clientHandlerEntry
}

func newClientMsgDispatcher() *ClientMsgDispatcher {
	return &ClientMsgDispatcher{
		msgID2EntryMap: make(map[clientpb.MsgId]*clientHandlerEntry),
	}
}

// RegisterClientRequest 向全局默认分发器注册客户端请求处理器（供各 msg_xxx_handler.go 在 init() 中自注册）
// 支持的目标 Actor 类型：*sessionactor.SessionActor、*accountactor.AccountActor、*playeractor.PlayerActor
func RegisterClientRequest[ActorT any, Req proto.Message](
	msgID clientpb.MsgId,
	handler func(targetActor ActorT, request Req),
) {
	actorType := reflect.TypeOf((*ActorT)(nil)).Elem()
	var targetKind targetActorKind
	switch actorType {
	case reflect.TypeOf((*sessionactor.SessionActor)(nil)):
		targetKind = targetKindSession
	case reflect.TypeOf((*accountactor.AccountActor)(nil)):
		targetKind = targetKindAccount
	case reflect.TypeOf((*playeractor.PlayerActor)(nil)):
		targetKind = targetKindPlayer
	default:
		panic(fmt.Sprintf("unsupported target actor type for client request: %v", actorType))
	}

	reqType := reflect.TypeOf((*Req)(nil)).Elem()
	if reqType.Kind() != reflect.Ptr {
		panic(fmt.Sprintf("client request proto type must be pointer, got %v", reqType))
	}
	reqElemType := reqType.Elem()

	entry := &clientHandlerEntry{
		targetKind: targetKind,
		msgID:      msgID,
		invoke: func(targetActorAny any, body []byte) {
			requestMessage := reflect.New(reqElemType).Interface().(Req)
			if len(body) > 0 {
				if err := proto.Unmarshal(body, requestMessage); err != nil {
					slog.Warn("unmarshal client request proto failed",
						"msgId", msgID.String(),
						"error", err,
					)
					return
				}
			}
			typedActor := targetActorAny.(ActorT)
			handler(typedActor, requestMessage)
		},
	}

	defaultDispatcher.mu.Lock()
	defer defaultDispatcher.mu.Unlock()
	if _, exists := defaultDispatcher.msgID2EntryMap[msgID]; exists {
		panic(fmt.Sprintf("duplicate client request handler for msgId=%s", msgID.String()))
	}
	defaultDispatcher.msgID2EntryMap[msgID] = entry
}

// DispatchFromSession 在 SessionActor 邮箱内按注册的目标 Actor 类型路由客户端消息
func (dispatcher *ClientMsgDispatcher) DispatchFromSession(
	sessionActor *sessionactor.SessionActor,
	msgID clientpb.MsgId,
	body []byte,
) {
	dispatcher.mu.RLock()
	entry := dispatcher.msgID2EntryMap[msgID]
	dispatcher.mu.RUnlock()

	if entry == nil {
		slog.Warn("unhandled client msg id",
			"sessionId", sessionActor.State.SessionID,
			"msgId", msgID.String(),
		)
		return
	}

	actorManager := singleton.Get[*actor.ActorManager]()
	switch entry.targetKind {
	case targetKindSession:
		entry.invoke(sessionActor, body)
	case targetKindAccount:
		if sessionActor.State.Account == "" {
			slog.Warn("reject account request before account login",
				"sessionId", sessionActor.State.SessionID,
				"msgId", msgID.String(),
			)
			return
		}
		_ = actorManager.PostProto(
			accountactor.AccountActorID{Account: sessionActor.State.Account},
			&rpcpb.AccountClientMsgAsk{
				SessionId: sessionActor.State.SessionID,
				MsgId:     int32(msgID),
				Body:      body,
			},
		)
	case targetKindPlayer:
		if sessionActor.State.PlayerID <= 0 {
			slog.Warn("reject player request before player login",
				"sessionId", sessionActor.State.SessionID,
				"msgId", msgID.String(),
			)
			return
		}
		_ = actorManager.PostProto(
			playeractor.PlayerActorID{PlayerID: sessionActor.State.PlayerID},
			&rpcpb.PlayerClientMsgAsk{
				SessionId: sessionActor.State.SessionID,
				MsgId:     int32(msgID),
				Body:      body,
			},
		)
	}
}

// DispatchInAccount 在 AccountActor 邮箱内执行已路由的客户端请求
func (dispatcher *ClientMsgDispatcher) DispatchInAccount(
	accountActor *accountactor.AccountActor,
	ask *rpcpb.AccountClientMsgAsk,
) {
	if ask.GetSessionId() != accountActor.State.SessionID {
		return
	}
	msgID := clientpb.MsgId(ask.GetMsgId())
	dispatcher.mu.RLock()
	entry := dispatcher.msgID2EntryMap[msgID]
	dispatcher.mu.RUnlock()
	if entry == nil || entry.targetKind != targetKindAccount {
		return
	}
	entry.invoke(accountActor, ask.GetBody())
}

// DispatchInPlayer 在 PlayerActor 邮箱内执行已路由的客户端请求
func (dispatcher *ClientMsgDispatcher) DispatchInPlayer(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerClientMsgAsk,
) {
	if ask.GetSessionId() != playerActor.State.SessionID {
		return
	}
	msgID := clientpb.MsgId(ask.GetMsgId())
	dispatcher.mu.RLock()
	entry := dispatcher.msgID2EntryMap[msgID]
	dispatcher.mu.RUnlock()
	if entry == nil || entry.targetKind != targetKindPlayer {
		return
	}
	entry.invoke(playerActor, ask.GetBody())
}
