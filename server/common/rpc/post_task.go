package rpc

/*
异步保序 RPC 投递任务单元
*/
type postTask struct {
	label string //异步 RPC 任务日志标识标签
	run   func() //异步通道执行的具体闭包任务函数
}
