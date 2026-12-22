package slgtransfer

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	transferactor "simplegoactor/server/game/modules/slgtransfer/actor"
	"simplegoactor/server/game/modules/slgtransfer/manager"
	"simplegoactor/server/game/modules/slgtransfer/model"
)

/*
同构切服引擎对外唯一服务入口（同时实现 playermgr.ForceKvkReturnHook）
*/
type SlgTransferService struct {
	slgTransferManager *manager.SlgTransferManager `inject:""` //执行跨服冻结、摘城/虚影、快照交接与无缝切服状态机
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgTransferService *SlgTransferService) Name() string { return "SlgTransferService" }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgTransferService *SlgTransferService) Init() error { return nil }

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (slgTransferService *SlgTransferService) Start() error { return nil }

/*
功能: Stop 优雅停止当前服务并关闭本服切服票据 SlgTransferActor
*/
func (slgTransferService *SlgTransferService) Stop() error {
	return actor.FinalizeProto[transferactor.SlgTransferActorID](&rpcpb.SlgTransferShutdownAsk{})
}

/*
功能: CallSlgTransferActorPeekToken 同步调用 SlgTransferActor 只读查询跨服切服登录 Token 对应的账号信息（不核销票据）
*/
func (slgTransferService *SlgTransferService) CallSlgTransferActorPeekToken(token string) (*model.TransferTokenEntry, bool) {
	return slgTransferService.slgTransferManager.CallSlgTransferActorPeekToken(token)
}

/*
功能: CallSlgTransferActorConsumeToken 同步调用 SlgTransferActor 核验并一次性消费跨服切服登录 Token 防止重放
*/
func (slgTransferService *SlgTransferService) CallSlgTransferActorConsumeToken(token string) (*model.TransferTokenEntry, bool) {
	return slgTransferService.slgTransferManager.CallSlgTransferActorConsumeToken(token)
}

/*
功能: HandleTransferPlayerIn 在目标同构游戏服接收跨服玩家完整快照、落库建城并签发一次性登录 Token
*/
func (slgTransferService *SlgTransferService) HandleTransferPlayerIn(gameTransferPlayerInAsk *rpcpb.GameTransferPlayerInAsk) (*rpcpb.GameTransferPlayerInAnswer, error) {
	return slgTransferService.slgTransferManager.HandleTransferPlayerIn(gameTransferPlayerInAsk)
}

/*
功能: HandleForceKvkReturnBatch 接收 Center 节流下发的 KvK 赛季结束强制返乡批次指令
*/
func (slgTransferService *SlgTransferService) HandleForceKvkReturnBatch(gameForceKvkReturnAsk *rpcpb.GameForceKvkReturnAsk) (*rpcpb.GameForceKvkReturnAnswer, error) {
	return slgTransferService.slgTransferManager.HandleForceKvkReturnBatch(gameForceKvkReturnAsk)
}

/*
功能: ExecutePlayerKvkExit 执行玩家离开 KvK 战场服并迁回原服的完整状态交接
*/
func (slgTransferService *SlgTransferService) ExecutePlayerKvkExit(playerActor *playeractor.PlayerActor, onlineRedirect bool) bool {
	return slgTransferService.slgTransferManager.RunPlayerKvkExit(playerActor, onlineRedirect)
}

/*
功能: HandleMigratePreview 校验并预览玩家永久迁服至各目标常规服的资格与条件
*/
func (slgTransferService *SlgTransferService) HandleMigratePreview(playerActor *playeractor.PlayerActor) {
	slgTransferService.slgTransferManager.HandleMigratePreview(playerActor)
}

/*
功能: HandleMigrateServer 执行玩家永久迁服冻结、摘城、跨服落档与重定向切服流程
*/
func (slgTransferService *SlgTransferService) HandleMigrateServer(playerActor *playeractor.PlayerActor, slgMigrateServerReq *clientpb.SlgMigrateServerReq) {
	slgTransferService.slgTransferManager.HandleMigrateServer(playerActor, slgMigrateServerReq)
}

/*
功能: HandleKvkInfo 查询当前 KvK 赛季阶段、倒计时与阵营积分概览
*/
func (slgTransferService *SlgTransferService) HandleKvkInfo(playerActor *playeractor.PlayerActor) {
	slgTransferService.slgTransferManager.HandleKvkInfo(playerActor)
}

/*
功能: HandleKvkEnter 处理玩家进入 KvK 跨服战场的完整冻结、虚影保护与切服交接流程
*/
func (slgTransferService *SlgTransferService) HandleKvkEnter(playerActor *playeractor.PlayerActor) {
	slgTransferService.slgTransferManager.HandleKvkEnter(playerActor)
}

/*
功能: HandleKvkExit 处理玩家主动离开 KvK 战场返回原服的完整切服交接流程
*/
func (slgTransferService *SlgTransferService) HandleKvkExit(playerActor *playeractor.PlayerActor) {
	slgTransferService.slgTransferManager.HandleKvkExit(playerActor)
}

// ==================== SlgTransferActor 邮箱回调薄入口 ====================

/*
功能: HandleIssueTransferToken Actor 邮箱回调：串行签发 30 秒一次性跨服切服票据
*/
func (slgTransferService *SlgTransferService) HandleIssueTransferToken(
	slgTransferActor *transferactor.SlgTransferActor,
	slgTransferTokenIssueAsk *rpcpb.SlgTransferTokenIssueAsk,
) (*rpcpb.SlgTransferTokenIssueAnswer, error) {
	return slgTransferService.slgTransferManager.HandleIssueTransferToken(slgTransferActor, slgTransferTokenIssueAsk)
}

/*
功能: HandlePeekTransferToken Actor 邮箱回调：只读查询一次性跨服切服票据
*/
func (slgTransferService *SlgTransferService) HandlePeekTransferToken(
	slgTransferActor *transferactor.SlgTransferActor,
	slgTransferTokenPeekAsk *rpcpb.SlgTransferTokenPeekAsk,
) (*rpcpb.SlgTransferTokenPeekAnswer, error) {
	return slgTransferService.slgTransferManager.HandlePeekTransferToken(slgTransferActor, slgTransferTokenPeekAsk)
}

/*
功能: HandleConsumeTransferToken Actor 邮箱回调：原子核销一次性跨服切服票据
*/
func (slgTransferService *SlgTransferService) HandleConsumeTransferToken(
	slgTransferActor *transferactor.SlgTransferActor,
	slgTransferTokenConsumeAsk *rpcpb.SlgTransferTokenConsumeAsk,
) (*rpcpb.SlgTransferTokenConsumeAnswer, error) {
	return slgTransferService.slgTransferManager.HandleConsumeTransferToken(slgTransferActor, slgTransferTokenConsumeAsk)
}

/*
功能: HandleShutdownTransfer Actor 邮箱回调：优雅停服关闭 SlgTransferActor
*/
func (slgTransferService *SlgTransferService) HandleShutdownTransfer(
	slgTransferActor *transferactor.SlgTransferActor,
	_ *rpcpb.SlgTransferShutdownAsk,
) (*rpcpb.SlgTransferShutdownAnswer, error) {
	return slgTransferService.slgTransferManager.HandleShutdownTransfer(slgTransferActor)
}
