package slgtransfer

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgtransfer/manager"
)

/*
同构切服引擎对外唯一服务入口（同时实现 playermgr.ForceKvkReturnHook）
*/
type SlgTransferService struct {
	slgTransferManager *manager.SlgTransferManager `inject:""` //执行跨服冻结、摘城/虚影、快照交接与无缝切服状态机
}

/*
功能: PeekTransferToken 只读查询跨服切服登录 Token 对应的账号信息（不核销票据）
*/
func (slgTransferService *SlgTransferService) PeekTransferToken(token string) (*manager.TransferTokenEntry, bool) {
	return slgTransferService.slgTransferManager.PeekTransferToken(token)
}

/*
功能: ConsumeTransferToken 核验并一次性消费跨服切服登录 Token 防止重放
*/
func (slgTransferService *SlgTransferService) ConsumeTransferToken(token string) (*manager.TransferTokenEntry, bool) {
	return slgTransferService.slgTransferManager.ConsumeTransferToken(token)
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
