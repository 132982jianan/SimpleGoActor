package network

import (
	"fmt"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/proto/clientpb"
)

type clientHandlerEntry struct {
	ownerType reflect.Type
	msgID     clientpb.MsgId
	invoke    func(ownerAny any, body []byte)
}

var defaultDispatcher = NewClientMsgDispatcher()

// DefaultDispatcher 返回 Game 节点全局唯一的客户端协议分发器单例
func DefaultDispatcher() *ClientMsgDispatcher {
	return defaultDispatcher
}

// ClientMsgDispatcher 框架层客户端协议注册与分发器（零业务耦合）
// 仅负责 MsgId -> (OwnerType, Handler) 映射、Protobuf 自动反序列化与按 Owner 类型匹配触发，
// 不感知任何业务 Actor 类型（Session / Account / Player）或会话路由状态；
// 消息在 Session / Account / Player 之间的逐层转发决策完全归属各业务领域层。
type ClientMsgDispatcher struct {
	mu             sync.RWMutex
	msgID2EntryMap map[clientpb.MsgId]*clientHandlerEntry
}

// NewClientMsgDispatcher 创建独立的客户端协议分发器实例
func NewClientMsgDispatcher() *ClientMsgDispatcher {
	return &ClientMsgDispatcher{
		msgID2EntryMap: make(map[clientpb.MsgId]*clientHandlerEntry),
	}
}

// RegisterClientRequest 向全局默认分发器注册客户端请求处理器（供各业务 msg_xxx_handler.go 在 init() 中自注册）
func RegisterClientRequest[OwnerT any, Req proto.Message](
	msgID clientpb.MsgId,
	handler func(owner OwnerT, request Req),
) {
	RegisterClientRequestTo(defaultDispatcher, msgID, handler)
}

// RegisterClientRequestTo 向指定分发器注册客户端请求处理器
func RegisterClientRequestTo[OwnerT any, Req proto.Message](
	dispatcher *ClientMsgDispatcher,
	msgID clientpb.MsgId,
	handler func(owner OwnerT, request Req),
) {
	if dispatcher == nil {
		panic("client msg dispatcher cannot be nil")
	}
	if handler == nil {
		panic(fmt.Sprintf("client request handler cannot be nil for msgId=%s", msgID.String()))
	}

	ownerType := reflect.TypeOf((*OwnerT)(nil)).Elem()
	reqType := reflect.TypeOf((*Req)(nil)).Elem()
	if reqType.Kind() != reflect.Ptr {
		panic(fmt.Sprintf("client request proto type must be pointer, got %v", reqType))
	}
	reqElemType := reqType.Elem()

	entry := &clientHandlerEntry{
		ownerType: ownerType,
		msgID:     msgID,
		invoke: func(ownerAny any, body []byte) {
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
			handler(ownerAny.(OwnerT), requestMessage)
		},
	}

	dispatcher.mu.Lock()
	defer dispatcher.mu.Unlock()
	if _, exists := dispatcher.msgID2EntryMap[msgID]; exists {
		panic(fmt.Sprintf("duplicate client request handler for msgId=%s", msgID.String()))
	}
	dispatcher.msgID2EntryMap[msgID] = entry
}

// Dispatch 按 Owner 类型精确匹配并分发客户端消息；若该 MsgId 未注册或归属其他 Owner 类型则返回 false
func Dispatch[OwnerT any](
	dispatcher *ClientMsgDispatcher,
	owner OwnerT,
	msgID clientpb.MsgId,
	body []byte,
) bool {
	if dispatcher == nil {
		return false
	}
	dispatcher.mu.RLock()
	entry := dispatcher.msgID2EntryMap[msgID]
	dispatcher.mu.RUnlock()

	if entry == nil || entry.ownerType != reflect.TypeOf((*OwnerT)(nil)).Elem() {
		return false
	}
	entry.invoke(owner, body)
	return true
}

// ValidateAllRequestsRegistered 启动期校验所有奇数客户端请求协议（*_REQ）均已注册处理器
func (dispatcher *ClientMsgDispatcher) ValidateAllRequestsRegistered() error {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	var missingMsgNames []string
	for msgValue, msgName := range clientpb.MsgId_name {
		if msgValue <= 0 || msgValue%2 == 0 {
			continue
		}
		if _, exists := dispatcher.msgID2EntryMap[clientpb.MsgId(msgValue)]; !exists {
			missingMsgNames = append(missingMsgNames, msgName)
		}
	}
	if len(missingMsgNames) > 0 {
		sort.Strings(missingMsgNames)
		return fmt.Errorf("missing client request handlers: %s", strings.Join(missingMsgNames, ", "))
	}
	return nil
}
