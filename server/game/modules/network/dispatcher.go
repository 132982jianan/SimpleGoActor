package network

import (
	"fmt"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
)

var protoMessageType = reflect.TypeOf((*proto.Message)(nil)).Elem()

/*
框架层客户端协议注册与分发器（零业务耦合、无全局状态） 仅负责 MsgId -> (OwnerType, Handler) 映射、Protobuf 自动反序列化与按 Owner 类型匹配触发， 不感知任何业务 Actor 类型（Session / Account / Player）或会话路由状态。
*/
type ClientMsgDispatcher struct {
	mu             sync.RWMutex                           //保护内部并发结构读写的互斥锁或读写锁
	msgID2EntryMap map[clientpb.MsgId]*clientHandlerEntry //客户端 MsgId 到对应处理器元数据的只读路由表
}

/*
功能: PostInject 在容器完成全部字段注入后，强制校验全部奇数客户端请求协议（*_REQ）均已完成绑定
*/
func (clientMsgDispatcher *ClientMsgDispatcher) PostInject(_ *di.Container) error {
	return clientMsgDispatcher.ValidateAllRequestsRegistered()
}

/*
功能: BindHandlers 统一将全部客户端协议处理器注册进 DI 容器（参与 `inject:""` 自动注入）并绑定至分发器 每个 handler 必须为非 nil 结构体指针且定义 `Handle(owner OwnerT, request ReqProto)` 方法。
*/
func BindHandlers(
	container *di.Container,
	clientMsgDispatcher *ClientMsgDispatcher,
	routes map[clientpb.MsgId]any,
) {
	if container == nil {
		panic("di container cannot be nil")
	}
	if clientMsgDispatcher == nil {
		panic("client msg clientMsgDispatcher cannot be nil")
	}

	messageIDs := make([]clientpb.MsgId, 0, len(routes))
	for messageID := range routes {
		messageIDs = append(messageIDs, messageID)
	}
	sort.Slice(messageIDs, func(leftIndex, rightIndex int) bool {
		return messageIDs[leftIndex] < messageIDs[rightIndex]
	})

	for _, messageID := range messageIDs {
		handler := routes[messageID]
		if handler == nil {
			panic(fmt.Sprintf("client request handler cannot be nil for msgId=%s", messageID.String()))
		}
		container.Provide(handler)
		bindSingleHandler(clientMsgDispatcher, messageID, handler)
	}
}

/*
功能: bindSingleHandler 通过反射解析客户端 Handler 签名并注册到 MsgId 分发表
*/
func bindSingleHandler(clientMsgDispatcher *ClientMsgDispatcher, messageID clientpb.MsgId, handler any) {
	handlerValue := reflect.ValueOf(handler)
	methodValue := handlerValue.MethodByName("Handle")
	if !methodValue.IsValid() {
		panic(fmt.Sprintf("client handler %T for msgId=%s must define Handle(owner, request) method", handler, messageID.String()))
	}

	methodType := methodValue.Type()
	if methodType.NumIn() != 2 || methodType.NumOut() != 0 {
		panic(fmt.Sprintf("client handler %T.Handle for msgId=%s must have signature func(owner, request), got %v",
			handler, messageID.String(), methodType))
	}

	ownerType := methodType.In(0)
	requestType := methodType.In(1)
	if requestType.Kind() != reflect.Ptr || !requestType.Implements(protoMessageType) {
		panic(fmt.Sprintf("client handler %T.Handle second parameter for msgId=%s must be proto.Message pointer, got %v",
			handler, messageID.String(), requestType))
	}
	requestElementType := requestType.Elem()

	entry := &clientHandlerEntry{
		ownerType: ownerType,
		msgID:     messageID,
		invoke: func(ownerAny any, body []byte) {
			requestValue := reflect.New(requestElementType)
			if len(body) > 0 {
				if err := proto.Unmarshal(body, requestValue.Interface().(proto.Message)); err != nil {
					slog.Warn("unmarshal client request proto failed",
						"msgId", messageID.String(),
						"error", err,
					)
					return
				}
			}
			methodValue.Call([]reflect.Value{reflect.ValueOf(ownerAny), requestValue})
		},
	}

	clientMsgDispatcher.mu.Lock()
	defer clientMsgDispatcher.mu.Unlock()
	if clientMsgDispatcher.msgID2EntryMap == nil {
		clientMsgDispatcher.msgID2EntryMap = make(map[clientpb.MsgId]*clientHandlerEntry)
	}
	if _, exists := clientMsgDispatcher.msgID2EntryMap[messageID]; exists {
		panic(fmt.Sprintf("duplicate client request handler for msgId=%s", messageID.String()))
	}
	clientMsgDispatcher.msgID2EntryMap[messageID] = entry
}

/*
功能: Dispatch 按 Owner 类型精确匹配并分发客户端消息；若该 MsgId 未注册或归属其他 Owner 类型则返回 false
*/
func Dispatch[OwnerT any](
	clientMsgDispatcher *ClientMsgDispatcher,
	owner OwnerT,
	messageID clientpb.MsgId,
	body []byte,
) bool {
	if clientMsgDispatcher == nil {
		return false
	}
	clientMsgDispatcher.mu.RLock()
	entry := clientMsgDispatcher.msgID2EntryMap[messageID]
	clientMsgDispatcher.mu.RUnlock()

	if entry == nil || entry.ownerType != reflect.TypeOf((*OwnerT)(nil)).Elem() {
		return false
	}
	entry.invoke(owner, body)
	return true
}

/*
功能: ValidateAllRequestsRegistered 启动期校验所有奇数客户端请求协议（*_REQ）均已注册处理器
*/
func (clientMsgDispatcher *ClientMsgDispatcher) ValidateAllRequestsRegistered() error {
	clientMsgDispatcher.mu.RLock()
	defer clientMsgDispatcher.mu.RUnlock()

	var missingMessageNames []string
	for messageValue, messageName := range clientpb.MsgId_name {
		if messageValue <= 0 || messageValue%2 == 0 {
			continue
		}
		if _, exists := clientMsgDispatcher.msgID2EntryMap[clientpb.MsgId(messageValue)]; !exists {
			missingMessageNames = append(missingMessageNames, messageName)
		}
	}
	if len(missingMessageNames) > 0 {
		sort.Strings(missingMessageNames)
		return fmt.Errorf("missing client request handlers: %s", strings.Join(missingMessageNames, ", "))
	}
	return nil
}
