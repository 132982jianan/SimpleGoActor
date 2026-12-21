package di

import "reflect"

/*
DI 容器内单个已注册 Bean 的类型与实例元数据
*/
type registeredBean struct {
	instance any          //DI 容器中注册的 Bean 单例对象值
	beanType reflect.Type //已注册 Bean 的 Go 反射类型
	regIndex int          //注册序列索引
}
