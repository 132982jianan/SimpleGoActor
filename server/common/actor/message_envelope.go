package actor

import "google.golang.org/protobuf/proto"

/*
投递至 Actor 无界邮箱的异步或同步消息信封
*/
type messageEnvelope struct {
	ask      proto.Message                                                               //消息信封承载的请求 Protobuf 载荷
	spawning bool                                                                        //标记 Actor 是否正在并发初始化创建中
	invoke   func(actorAny any, askMessage proto.Message, spawning bool) (proto.Message, error) //封装具体业务消息处理函数的统一闭包
	replyCh  chan callResult                                                             //同步 CallProto 等待结果回传的单缓冲通道
}
