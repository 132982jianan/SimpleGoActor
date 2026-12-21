package di

import "simplegoactor/server/common/lifecycle"

/*
DI 容器内带启动顺序权重的生命周期服务条目
*/
type orderedService struct {
	service  lifecycle.IService //生命周期服务接口实现
	order    int                //生命周期服务启动优先级数值（越小越先启动）
	regIndex int                //注册序列索引
}
