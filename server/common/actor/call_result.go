package actor

import "google.golang.org/protobuf/proto"

/*
Actor 同步 CallProto 调用的返回载荷与错误封装
*/
type callResult struct {
	answer proto.Message //同步调用成功返回的 Protobuf 响应消息
	err    error         //异步或同步执行产生的错误对象
}
