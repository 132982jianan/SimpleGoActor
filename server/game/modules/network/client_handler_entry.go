package network

import (
	"reflect"

	"simplegoactor/server/common/proto/clientpb"
)

/*
客户端上行 MsgId 对应的消息类型、路由域与处理函数元数据
*/
type clientHandlerEntry struct {
	ownerType reflect.Type                    //客户端协议归属路由域（Session/Account/Player）
	msgID     clientpb.MsgId                  //客户端协议消息号枚举值
	invoke    func(ownerAny any, body []byte) //封装具体业务消息处理函数的统一闭包
}
