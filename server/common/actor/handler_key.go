package actor

import "reflect"

/*
Actor 类型与请求消息类型组成的路由查找键
*/
type handlerKey struct {
	actorIDType reflect.Type //当前 ActorGroup 绑定的 ActorID 反射类型
	askType     reflect.Type //处理器接收的请求 Protobuf 反射类型
}
