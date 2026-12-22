package actor

import (
	"reflect"

	"google.golang.org/protobuf/proto"
)

/*
已注册的 Actor 消息处理器元信息与反射调用包装
*/
type handlerDescriptor struct {
	allowSpawn   bool                                                                        //收到该消息时若目标 Actor 不存在是否自动创建
	allowRequest bool                                                                        //处理器是否支持同步 CallProto 请求响应模式
	answerType   reflect.Type                                                                //处理器期望返回的响应 Protobuf 反射类型
	invoke       func(actorAny any, askMessage proto.Message, spawning bool) (proto.Message, error) //封装具体业务消息处理函数的统一闭包
}
