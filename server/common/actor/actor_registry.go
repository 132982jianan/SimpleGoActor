package actor

import (
	"fmt"
	"reflect"
	"strings"

	"google.golang.org/protobuf/proto"
)

/*
Actor 类型与请求消息类型组成的路由查找键
*/
type handlerKey struct {
	actorIDType reflect.Type //当前 ActorGroup 绑定的 ActorID 反射类型
	askType     reflect.Type //处理器接收的请求 Protobuf 反射类型
}

/*
已注册的 Actor 消息处理器元信息与反射调用包装
*/
type handlerDescriptor struct {
	allowSpawn   bool                                                                        //收到该消息时若目标 Actor 不存在是否自动创建
	allowRequest bool                                                                        //处理器是否支持同步 CallProto 请求响应模式
	answerType   reflect.Type                                                                //处理器期望返回的响应 Protobuf 反射类型
	invoke       func(actorAny any, ask proto.Message, spawning bool) (proto.Message, error) //封装具体业务消息处理函数的统一闭包
}

/*
功能: validateProtoNaming 校验注册的 Actor 请求/响应 Protobuf 类型名是否严格满足 Ask/Answer 规范
*/
func validateProtoNaming(askType reflect.Type, answerType reflect.Type) {
	askName := protoStructName(askType)
	if !strings.HasSuffix(askName, "Ask") {
		panic(fmt.Sprintf("actor ask message %q must end with 'Ask'", askName))
	}
	answerName := protoStructName(answerType)
	if !strings.HasSuffix(answerName, "Answer") {
		panic(fmt.Sprintf("actor answer message %q must end with 'Answer'", answerName))
	}
	expectedAnswerName := strings.TrimSuffix(askName, "Ask") + "Answer"
	if answerName != expectedAnswerName {
		panic(fmt.Sprintf("actor message pair mismatch: ask %q must pair with %q, got %q", askName, expectedAnswerName, answerName))
	}
}

/*
功能: protoStructName 提取 Protobuf 消息结构体的简短类型名用于命名规范校验
*/
func protoStructName(messageType reflect.Type) string {
	if messageType == nil {
		return ""
	}
	for messageType.Kind() == reflect.Ptr {
		messageType = messageType.Elem()
	}
	return messageType.Name()
}

/*
功能: defaultStateFactory 使用反射为未显式指定构造器的 Actor 状态类型分配零值实例
*/
func defaultStateFactory[State any]() func() State {
	stateType := reflect.TypeOf((*State)(nil)).Elem()
	if stateType.Kind() == reflect.Ptr {
		elemType := stateType.Elem()
		return func() State {
			return reflect.New(elemType).Interface().(State)
		}
	}
	return func() State {
		var zero State
		return zero
	}
}

/*
绑定单一 ActorID / State 的消息注册构建器（与 Kotlin serve<ActorId, ActorState> 对齐）
*/
type RegistryBuilder[ID ActorID, State any] struct {
	actorManager *ActorManager //注入 actorManager 封装对应领域核心业务逻辑
}

/*
功能: Serve 在默认 ActorManager 上为指定 ActorID / State 创建类型化消息注册构建器并初始化对应 ActorGroup
*/
func Serve[ID ActorID, State any]() *RegistryBuilder[ID, State] {
	return ServeWith[ID, State](defaultActorManager())
}

/*
功能: ServeWith 在指定 ActorManager 上为指定 ActorID / State 创建类型化消息注册构建器（供单元测试多实例隔离使用）
*/
func ServeWith[ID ActorID, State any](actorManager *ActorManager) *RegistryBuilder[ID, State] {
	if actorManager == nil {
		panic("actor manager cannot be nil")
	}
	idType := reflect.TypeOf((*ID)(nil)).Elem()
	actorManager.ensureGroup(idType, func() actorGroupRuntime {
		return NewActorGroup[ID, State](defaultStateFactory[State]())
	})
	return &RegistryBuilder[ID, State]{actorManager: actorManager}
}

/*
Actor 消息处理器约束：同时支持带 Ask 参数或无 Ask 参数（空通知类 Ask）的业务方法， 让所有 actorhandler 注册语句保持完全一致的单行写法，同时避免在业务层暴露无用的空 Ask 参数。
*/
type ProtoHandler[ID ActorID, State any, Ask proto.Message, Answer proto.Message] interface {
	func(*Actor[ID, State], Ask) (Answer, error) | func(*Actor[ID, State]) (Answer, error)
}

func adaptProtoHandler[ID ActorID, State any, Ask proto.Message, Answer proto.Message, H ProtoHandler[ID, State, Ask, Answer]](
	handler H,
) func(targetActor *Actor[ID, State], ask Ask, spawning bool) (Answer, error) {
	switch typedHandler := any(handler).(type) {
	case func(*Actor[ID, State], Ask) (Answer, error):
		if typedHandler == nil {
			panic("actor handler cannot be nil")
		}
		return func(targetActor *Actor[ID, State], ask Ask, _ bool) (Answer, error) {
			return typedHandler(targetActor, ask)
		}
	case func(*Actor[ID, State]) (Answer, error):
		if typedHandler == nil {
			panic("actor handler cannot be nil")
		}
		return func(targetActor *Actor[ID, State], _ Ask, _ bool) (Answer, error) {
			return typedHandler(targetActor)
		}
	default:
		panic("unsupported actor handler signature")
	}
}

// ProtoSpawn 注册仅在 Actor 不存在时触发创建与初始化的消息处理器（spawn=true, request=false）
// 显式在类型参数首位声明 [Ask, Answer]，确保在 xxx_actor_handler.go 一眼看清入站与回包协议。
func ProtoSpawn[Ask proto.Message, Answer proto.Message, ID ActorID, State any, H ProtoHandler[ID, State, Ask, Answer]](
	builder *RegistryBuilder[ID, State],
	handler H,
) {
	registerProtoHandler[ID, State, Ask, Answer](builder, true, false, adaptProtoHandler[ID, State, Ask, Answer](handler))
}

// ProtoRequest 注册仅投递给已存在 Actor 的消息处理器（spawn=false, request=true）
// 显式在类型参数首位声明 [Ask, Answer]，确保在 xxx_actor_handler.go 一眼看清入站与回包协议。
func ProtoRequest[Ask proto.Message, Answer proto.Message, ID ActorID, State any, H ProtoHandler[ID, State, Ask, Answer]](
	builder *RegistryBuilder[ID, State],
	handler H,
) {
	registerProtoHandler[ID, State, Ask, Answer](builder, false, true, adaptProtoHandler[ID, State, Ask, Answer](handler))
}

// ProtoRequestSpawn 注册自动创建或直接投递的消息处理器（spawn=true, request=true）
// 显式在类型参数首位声明 [Ask, Answer]，无需关注 spawning 标记时使用本方法。
func ProtoRequestSpawn[Ask proto.Message, Answer proto.Message, ID ActorID, State any, H ProtoHandler[ID, State, Ask, Answer]](
	builder *RegistryBuilder[ID, State],
	handler H,
) {
	registerProtoHandler[ID, State, Ask, Answer](builder, true, true, adaptProtoHandler[ID, State, Ask, Answer](handler))
}

/*
功能: ProtoRequestSpawnWithFlag 注册自动创建或直接投递且需要区分首次创建（spawning）的消息处理器
*/
func ProtoRequestSpawnWithFlag[Ask proto.Message, Answer proto.Message, ID ActorID, State any](
	builder *RegistryBuilder[ID, State],
	handler func(targetActor *Actor[ID, State], ask Ask, spawning bool) (Answer, error),
) {
	registerProtoHandler[ID, State, Ask, Answer](builder, true, true, handler)
}

/*
功能: registerProtoHandler 底层通用方法，将强类型 Protobuf 回调函数绑定至指定 ActorGroup
*/
func registerProtoHandler[ID ActorID, State any, Ask proto.Message, Answer proto.Message](
	builder *RegistryBuilder[ID, State],
	allowSpawn bool,
	allowRequest bool,
	handler func(targetActor *Actor[ID, State], ask Ask, spawning bool) (Answer, error),
) {
	if builder == nil || builder.actorManager == nil {
		panic("actor registry builder cannot be nil")
	}
	if handler == nil {
		panic("actor handler cannot be nil")
	}

	idType := reflect.TypeOf((*ID)(nil)).Elem()
	askType := reflect.TypeOf((*Ask)(nil)).Elem()
	answerType := reflect.TypeOf((*Answer)(nil)).Elem()

	validateProtoNaming(askType, answerType)

	builder.actorManager.ensureGroup(idType, func() actorGroupRuntime {
		return NewActorGroup[ID, State](defaultStateFactory[State]())
	})

	descriptor := &handlerDescriptor{
		allowSpawn:   allowSpawn,
		allowRequest: allowRequest,
		answerType:   answerType,
		invoke: func(actorAny any, askMessage proto.Message, spawning bool) (proto.Message, error) {
			typedActor := actorAny.(*Actor[ID, State])
			typedAsk := askMessage.(Ask)
			return handler(typedActor, typedAsk, spawning)
		},
	}

	builder.actorManager.registerDescriptor(handlerKey{
		actorIDType: idType,
		askType:     askType,
	}, descriptor)
}
