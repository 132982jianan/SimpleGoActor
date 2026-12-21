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
客户端上行 MsgId 对应的消息类型、路由域与处理函数元数据
*/
type clientHandlerEntry struct {
	ownerType reflect.Type                    //客户端协议归属路由域（Session/Account/Player）
	msgID     clientpb.MsgId                  //客户端协议消息号枚举值
	invoke    func(ownerAny any, body []byte) //封装具体业务消息处理函数的统一闭包
}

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

	msgIDs := make([]clientpb.MsgId, 0, len(routes))
	for msgID := range routes {
		msgIDs = append(msgIDs, msgID)
	}
	sort.Slice(msgIDs, func(leftIndex, rightIndex int) bool {
		return msgIDs[leftIndex] < msgIDs[rightIndex]
	})

	for _, msgID := range msgIDs {
		handler := routes[msgID]
		if handler == nil {
			panic(fmt.Sprintf("client request handler cannot be nil for msgId=%s", msgID.String()))
		}
		container.Provide(handler)
		bindSingleHandler(clientMsgDispatcher, msgID, handler)
	}
}

/*
功能: bindSingleHandler 通过反射解析客户端 Handler 签名并注册到 MsgId 分发表
*/
func bindSingleHandler(clientMsgDispatcher *ClientMsgDispatcher, msgID clientpb.MsgId, handler any) {
	handlerValue := reflect.ValueOf(handler)
	methodValue := handlerValue.MethodByName("Handle")
	if !methodValue.IsValid() {
		panic(fmt.Sprintf("client handler %T for msgId=%s must define Handle(owner, request) method", handler, msgID.String()))
	}

	methodType := methodValue.Type()
	if methodType.NumIn() != 2 || methodType.NumOut() != 0 {
		panic(fmt.Sprintf("client handler %T.Handle for msgId=%s must have signature func(owner, request), got %v",
			handler, msgID.String(), methodType))
	}

	ownerType := methodType.In(0)
	reqType := methodType.In(1)
	if reqType.Kind() != reflect.Ptr || !reqType.Implements(protoMessageType) {
		panic(fmt.Sprintf("client handler %T.Handle second parameter for msgId=%s must be proto.Message pointer, got %v",
			handler, msgID.String(), reqType))
	}
	reqElemType := reqType.Elem()

	entry := &clientHandlerEntry{
		ownerType: ownerType,
		msgID:     msgID,
		invoke: func(ownerAny any, body []byte) {
			reqVal := reflect.New(reqElemType)
			if len(body) > 0 {
				if err := proto.Unmarshal(body, reqVal.Interface().(proto.Message)); err != nil {
					slog.Warn("unmarshal client request proto failed",
						"msgId", msgID.String(),
						"error", err,
					)
					return
				}
			}
			methodValue.Call([]reflect.Value{reflect.ValueOf(ownerAny), reqVal})
		},
	}

	clientMsgDispatcher.mu.Lock()
	defer clientMsgDispatcher.mu.Unlock()
	if clientMsgDispatcher.msgID2EntryMap == nil {
		clientMsgDispatcher.msgID2EntryMap = make(map[clientpb.MsgId]*clientHandlerEntry)
	}
	if _, exists := clientMsgDispatcher.msgID2EntryMap[msgID]; exists {
		panic(fmt.Sprintf("duplicate client request handler for msgId=%s", msgID.String()))
	}
	clientMsgDispatcher.msgID2EntryMap[msgID] = entry
}

/*
功能: Dispatch 按 Owner 类型精确匹配并分发客户端消息；若该 MsgId 未注册或归属其他 Owner 类型则返回 false
*/
func Dispatch[OwnerT any](
	clientMsgDispatcher *ClientMsgDispatcher,
	owner OwnerT,
	msgID clientpb.MsgId,
	body []byte,
) bool {
	if clientMsgDispatcher == nil {
		return false
	}
	clientMsgDispatcher.mu.RLock()
	entry := clientMsgDispatcher.msgID2EntryMap[msgID]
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

	var missingMsgNames []string
	for msgValue, msgName := range clientpb.MsgId_name {
		if msgValue <= 0 || msgValue%2 == 0 {
			continue
		}
		if _, exists := clientMsgDispatcher.msgID2EntryMap[clientpb.MsgId(msgValue)]; !exists {
			missingMsgNames = append(missingMsgNames, msgName)
		}
	}
	if len(missingMsgNames) > 0 {
		sort.Strings(missingMsgNames)
		return fmt.Errorf("missing client request handlers: %s", strings.Join(missingMsgNames, ", "))
	}
	return nil
}
