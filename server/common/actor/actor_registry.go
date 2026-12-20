package actor

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"google.golang.org/protobuf/proto"
)

type handlerKey struct {
	actorIDType reflect.Type
	askType     reflect.Type
}

type handlerDescriptor struct {
	allowSpawn   bool
	allowRequest bool
	answerType   reflect.Type
	invoke       func(ctx context.Context, actorAny any, ask proto.Message, spawning bool) (proto.Message, error)
}

func validateProtoNaming(askType reflect.Type, answerType reflect.Type) {
	askName := protoStructName(askType)
	if !strings.HasSuffix(askName, "Ask") {
		panic(fmt.Sprintf("actor ask message %q must end with 'Ask'", askName))
	}
	answerName := protoStructName(answerType)
	if !strings.HasSuffix(answerName, "Answer") {
		panic(fmt.Sprintf("actor answer message %q must end with 'Answer'", answerName))
	}
}

func protoStructName(messageType reflect.Type) string {
	if messageType == nil {
		return ""
	}
	for messageType.Kind() == reflect.Ptr {
		messageType = messageType.Elem()
	}
	return messageType.Name()
}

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

// ProtoSpawn 注册仅在 Actor 不存在时触发创建与初始化的消息处理器（spawn=true, request=false）
func ProtoSpawn[ID ActorID, State any, Ask proto.Message, Answer proto.Message](
	actorManager *ActorManager,
	handler func(ctx context.Context, targetActor *Actor[ID, State], ask Ask) (Answer, error),
) {
	registerProtoHandler[ID, State, Ask, Answer](
		actorManager,
		true,
		false,
		func(ctx context.Context, targetActor *Actor[ID, State], ask Ask, _ bool) (Answer, error) {
			return handler(ctx, targetActor, ask)
		},
	)
}

// ProtoRequest 注册仅投递给已存在 Actor 的消息处理器（spawn=false, request=true）
func ProtoRequest[ID ActorID, State any, Ask proto.Message, Answer proto.Message](
	actorManager *ActorManager,
	handler func(ctx context.Context, targetActor *Actor[ID, State], ask Ask) (Answer, error),
) {
	registerProtoHandler[ID, State, Ask, Answer](
		actorManager,
		false,
		true,
		func(ctx context.Context, targetActor *Actor[ID, State], ask Ask, _ bool) (Answer, error) {
			return handler(ctx, targetActor, ask)
		},
	)
}

// ProtoRequestSpawn 注册自动创建或直接投递的消息处理器（spawn=true, request=true）
func ProtoRequestSpawn[ID ActorID, State any, Ask proto.Message, Answer proto.Message](
	actorManager *ActorManager,
	handler func(ctx context.Context, targetActor *Actor[ID, State], ask Ask, spawning bool) (Answer, error),
) {
	registerProtoHandler[ID, State, Ask, Answer](actorManager, true, true, handler)
}

func registerProtoHandler[ID ActorID, State any, Ask proto.Message, Answer proto.Message](
	actorManager *ActorManager,
	allowSpawn bool,
	allowRequest bool,
	handler func(ctx context.Context, targetActor *Actor[ID, State], ask Ask, spawning bool) (Answer, error),
) {
	if actorManager == nil {
		panic("actor manager cannot be nil")
	}
	if handler == nil {
		panic("actor handler cannot be nil")
	}

	idType := reflect.TypeOf((*ID)(nil)).Elem()
	askType := reflect.TypeOf((*Ask)(nil)).Elem()
	answerType := reflect.TypeOf((*Answer)(nil)).Elem()

	validateProtoNaming(askType, answerType)

	actorManager.ensureGroup(idType, func() actorGroupRuntime {
		return NewActorGroup[ID, State](defaultStateFactory[State]())
	})

	descriptor := &handlerDescriptor{
		allowSpawn:   allowSpawn,
		allowRequest: allowRequest,
		answerType:   answerType,
		invoke: func(ctx context.Context, actorAny any, askMessage proto.Message, spawning bool) (proto.Message, error) {
			typedActor := actorAny.(*Actor[ID, State])
			typedAsk := askMessage.(Ask)
			return handler(ctx, typedActor, typedAsk, spawning)
		},
	}

	actorManager.registerDescriptor(handlerKey{
		actorIDType: idType,
		askType:     askType,
	}, descriptor)
}
