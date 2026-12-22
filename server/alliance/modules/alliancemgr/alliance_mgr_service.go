package alliancemgr

import (
	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/alliance/modules/alliancemgr/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
独立联盟服分服索引管理领域对外唯一服务入口（管理 AllianceMgrActor{SectorID}）
*/
type AllianceMgrService struct {
	allianceMgrManager *manager.AllianceMgrManager `inject:""` //执行单区服联盟列表、重名校验与成员归属索引逻辑
}

/*
功能: Name 返回服务名称
*/
func (allianceMgrService *AllianceMgrService) Name() string { return "AllianceMgrService" }

/*
功能: Init 初始化服务
*/
func (allianceMgrService *AllianceMgrService) Init() error { return nil }

/*
功能: Start 启动服务（各区服 AllianceMgrActor 按首次访问懒加载）
*/
func (allianceMgrService *AllianceMgrService) Start() error { return nil }

/*
功能: Stop 停服优雅关闭全部区服 AllianceMgrActor
*/
func (allianceMgrService *AllianceMgrService) Stop() error {
	return actor.FinalizeProto[mgractor.AllianceMgrActorID](&rpcpb.AllianceMgrShutdownAsk{})
}

/*
功能: HandleListSectorAlliances Actor 邮箱回调：按关键字查询本服联盟列表
*/
func (allianceMgrService *AllianceMgrService) HandleListSectorAlliances(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrListAsk *rpcpb.AllianceMgrListAsk) (*rpcpb.AllianceMgrListAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleListSectorAlliances(allianceMgrActor, allianceMgrListAsk)
}

/*
功能: HandleReserveCreateAlliance Actor 邮箱回调：校验并预占建盟名称、简称与联盟 ID
*/
func (allianceMgrService *AllianceMgrService) HandleReserveCreateAlliance(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrCreateAsk *rpcpb.AllianceMgrCreateAsk) (*rpcpb.AllianceMgrCreateAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleReserveCreateAlliance(allianceMgrActor, allianceMgrCreateAsk)
}

/*
功能: HandleLookupPlayerAlliance Actor 邮箱回调：反查玩家所属联盟 ID
*/
func (allianceMgrService *AllianceMgrService) HandleLookupPlayerAlliance(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrLookupPlayerAsk *rpcpb.AllianceMgrLookupPlayerAsk) (*rpcpb.AllianceMgrLookupPlayerAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleLookupPlayerAlliance(allianceMgrActor, allianceMgrLookupPlayerAsk)
}

/*
功能: HandleBindPlayerAlliance Actor 邮箱回调：绑定玩家归属联盟索引
*/
func (allianceMgrService *AllianceMgrService) HandleBindPlayerAlliance(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrBindPlayerAsk *rpcpb.AllianceMgrBindPlayerAsk) (*rpcpb.AllianceMgrBindPlayerAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleBindPlayerAlliance(allianceMgrActor, allianceMgrBindPlayerAsk)
}

/*
功能: HandleUnbindPlayerAlliance Actor 邮箱回调：解绑玩家归属联盟索引
*/
func (allianceMgrService *AllianceMgrService) HandleUnbindPlayerAlliance(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrUnbindPlayerAsk *rpcpb.AllianceMgrUnbindPlayerAsk) (*rpcpb.AllianceMgrUnbindPlayerAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleUnbindPlayerAlliance(allianceMgrActor, allianceMgrUnbindPlayerAsk)
}

/*
功能: HandleUpdateAllianceSummary Actor 邮箱回调：更新联盟摘要缓存
*/
func (allianceMgrService *AllianceMgrService) HandleUpdateAllianceSummary(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrUpdateSummaryAsk *rpcpb.AllianceMgrUpdateSummaryAsk) (*rpcpb.AllianceMgrUpdateSummaryAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleUpdateAllianceSummary(allianceMgrActor, allianceMgrUpdateSummaryAsk)
}

/*
功能: HandleDeleteAllianceIndex Actor 邮箱回调：解散联盟释放名称与摘要索引
*/
func (allianceMgrService *AllianceMgrService) HandleDeleteAllianceIndex(allianceMgrActor *mgractor.AllianceMgrActor, allianceMgrDeleteAllianceAsk *rpcpb.AllianceMgrDeleteAllianceAsk) (*rpcpb.AllianceMgrDeleteAllianceAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleDeleteAllianceIndex(allianceMgrActor, allianceMgrDeleteAllianceAsk)
}

/*
功能: HandleShutdownAllianceMgr Actor 邮箱回调：停服关闭单区服联盟管理 Actor
*/
func (allianceMgrService *AllianceMgrService) HandleShutdownAllianceMgr(allianceMgrActor *mgractor.AllianceMgrActor, _ *rpcpb.AllianceMgrShutdownAsk) (*rpcpb.AllianceMgrShutdownAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleShutdownAllianceMgr(allianceMgrActor)
}

/*
功能: normalizeSectorID 规范化默认区服ID
*/
func normalizeSectorID(sectorID int32) int32 {
	if sectorID <= 0 {
		return 1
	}
	return sectorID
}

/*
功能: CallAllianceMgrActorList 同步调用 AllianceMgrActor 查询指定区服的联盟列表
*/
func (allianceMgrService *AllianceMgrService) CallAllianceMgrActorList(allianceRpcListAsk *rpcpb.AllianceRpcListAsk) (*rpcpb.AllianceRpcListAnswer, error) {
	sectorID := normalizeSectorID(allianceRpcListAsk.GetSectorId())
	allianceMgrListAnswer, err := actor.CallProto[*rpcpb.AllianceMgrListAnswer](
		mgractor.AllianceMgrActorID{SectorID: sectorID},
		&rpcpb.AllianceMgrListAsk{Keyword: allianceRpcListAsk.GetKeyword()},
	)
	if err != nil || allianceMgrListAnswer == nil {
		return &rpcpb.AllianceRpcListAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.AllianceRpcListAnswer{ErrorCode: allianceMgrListAnswer.GetErrorCode(), PayloadRaw: allianceMgrListAnswer.GetPayloadRaw()}, nil
}

/*
功能: CallAllianceMgrActorCreate 同步调用 AllianceMgrActor 校验建盟重名与简称并预分配新联盟ID
*/
func (allianceMgrService *AllianceMgrService) CallAllianceMgrActorCreate(allianceRpcCreateAsk *rpcpb.AllianceRpcCreateAsk) (int64, string, string, int32) {
	// 1. 规范化区服ID并调用本服 AllianceMgrActor 预占名称与新联盟ID
	sectorID := normalizeSectorID(allianceRpcCreateAsk.GetSectorId())
	allianceMgrCreateAnswer, err := actor.CallProto[*rpcpb.AllianceMgrCreateAnswer](
		mgractor.AllianceMgrActorID{SectorID: sectorID},
		&rpcpb.AllianceMgrCreateAsk{
			SectorId: sectorID,
			PlayerId: allianceRpcCreateAsk.GetPlayerId(),
			Nickname: allianceRpcCreateAsk.GetNickname(),
			Power:    allianceRpcCreateAsk.GetPower(),
			Name:     allianceRpcCreateAsk.GetName(),
			Tag:      allianceRpcCreateAsk.GetTag(),
			Notice:   allianceRpcCreateAsk.GetNotice(),
		},
	)

	// 2. 校验预占结果并返回分配的联盟ID、名称与简称
	if err != nil || allianceMgrCreateAnswer == nil {
		return 0, "", "", int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
	}
	if !allianceMgrCreateAnswer.GetOk() {
		return 0, "", "", allianceMgrCreateAnswer.GetErrorCode()
	}
	return allianceMgrCreateAnswer.GetAllianceId(), allianceMgrCreateAnswer.GetName(), allianceMgrCreateAnswer.GetTag(), int32(clientpb.ErrorCode_ERROR_CODE_OK)
}

/*
功能: CallAllianceMgrActorLookupPlayer 同步调用 AllianceMgrActor 反查指定区服内玩家所属的联盟ID
*/
func (allianceMgrService *AllianceMgrService) CallAllianceMgrActorLookupPlayer(sectorID int32, playerID int64) int64 {
	sectorID = normalizeSectorID(sectorID)
	allianceMgrLookupPlayerAnswer, err := actor.CallProto[*rpcpb.AllianceMgrLookupPlayerAnswer](
		mgractor.AllianceMgrActorID{SectorID: sectorID},
		&rpcpb.AllianceMgrLookupPlayerAsk{PlayerId: playerID},
	)
	if err != nil || allianceMgrLookupPlayerAnswer == nil || !allianceMgrLookupPlayerAnswer.GetOk() {
		return 0
	}
	return allianceMgrLookupPlayerAnswer.GetAllianceId()
}
