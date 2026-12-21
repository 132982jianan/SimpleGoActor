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
	actorManager       *actor.ActorManager         `inject:""` //向 AllianceMgrActor 投递或同步调用邮箱消息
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
	return actor.FinalizeProtoWith[mgractor.AllianceMgrActorID](allianceMgrService.actorManager, &rpcpb.AllianceMgrShutdownAsk{})
}

/*
功能: HandleListSectorAlliances Actor 邮箱回调：按关键字查询本服联盟列表
*/
func (allianceMgrService *AllianceMgrService) HandleListSectorAlliances(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrListAsk) (*rpcpb.AllianceMgrListAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleListSectorAlliances(allianceMgrActor, ask)
}

/*
功能: HandleReserveCreateAlliance Actor 邮箱回调：校验并预占建盟名称、简称与联盟 ID
*/
func (allianceMgrService *AllianceMgrService) HandleReserveCreateAlliance(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrCreateAsk) (*rpcpb.AllianceMgrCreateAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleReserveCreateAlliance(allianceMgrActor, ask)
}

/*
功能: HandleLookupPlayerAlliance Actor 邮箱回调：反查玩家所属联盟 ID
*/
func (allianceMgrService *AllianceMgrService) HandleLookupPlayerAlliance(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrLookupPlayerAsk) (*rpcpb.AllianceMgrLookupPlayerAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleLookupPlayerAlliance(allianceMgrActor, ask)
}

/*
功能: HandleBindPlayerAlliance Actor 邮箱回调：绑定玩家归属联盟索引
*/
func (allianceMgrService *AllianceMgrService) HandleBindPlayerAlliance(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrBindPlayerAsk) (*rpcpb.AllianceMgrBindPlayerAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleBindPlayerAlliance(allianceMgrActor, ask)
}

/*
功能: HandleUnbindPlayerAlliance Actor 邮箱回调：解绑玩家归属联盟索引
*/
func (allianceMgrService *AllianceMgrService) HandleUnbindPlayerAlliance(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrUnbindPlayerAsk) (*rpcpb.AllianceMgrUnbindPlayerAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleUnbindPlayerAlliance(allianceMgrActor, ask)
}

/*
功能: HandleUpdateAllianceSummary Actor 邮箱回调：更新联盟摘要缓存
*/
func (allianceMgrService *AllianceMgrService) HandleUpdateAllianceSummary(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrUpdateSummaryAsk) (*rpcpb.AllianceMgrUpdateSummaryAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleUpdateAllianceSummary(allianceMgrActor, ask)
}

/*
功能: HandleDeleteAllianceIndex Actor 邮箱回调：解散联盟释放名称与摘要索引
*/
func (allianceMgrService *AllianceMgrService) HandleDeleteAllianceIndex(allianceMgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrDeleteAllianceAsk) (*rpcpb.AllianceMgrDeleteAllianceAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleDeleteAllianceIndex(allianceMgrActor, ask)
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
功能: HandleListAlliances 查询指定区服的联盟列表
*/
func (allianceMgrService *AllianceMgrService) HandleListAlliances(req *rpcpb.AllianceRpcListAsk) (*rpcpb.AllianceRpcListAnswer, error) {
	sectorID := normalizeSectorID(req.GetSectorId())
	ans, err := actor.CallProtoWith[*rpcpb.AllianceMgrListAnswer](
		allianceMgrService.actorManager,
		mgractor.AllianceMgrActorID{SectorID: sectorID},
		&rpcpb.AllianceMgrListAsk{Keyword: req.GetKeyword()},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcListAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.AllianceRpcListAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: ReserveCreateAlliance 校验建盟重名与简称并预分配新联盟ID
*/
func (allianceMgrService *AllianceMgrService) ReserveCreateAlliance(req *rpcpb.AllianceRpcCreateAsk) (int64, string, string, int32) {
	sectorID := normalizeSectorID(req.GetSectorId())
	ans, err := actor.CallProtoWith[*rpcpb.AllianceMgrCreateAnswer](
		allianceMgrService.actorManager,
		mgractor.AllianceMgrActorID{SectorID: sectorID},
		&rpcpb.AllianceMgrCreateAsk{
			SectorId: sectorID,
			PlayerId: req.GetPlayerId(),
			Nickname: req.GetNickname(),
			Power:    req.GetPower(),
			Name:     req.GetName(),
			Tag:      req.GetTag(),
			Notice:   req.GetNotice(),
		},
	)
	if err != nil || ans == nil {
		return 0, "", "", int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
	}
	if !ans.GetOk() {
		return 0, "", "", ans.GetErrorCode()
	}
	return ans.GetAllianceId(), ans.GetName(), ans.GetTag(), int32(clientpb.ErrorCode_ERROR_CODE_OK)
}

/*
功能: LookupPlayerAllianceID 反查指定区服内玩家所属的联盟ID
*/
func (allianceMgrService *AllianceMgrService) LookupPlayerAllianceID(sectorID int32, playerID int64) int64 {
	sectorID = normalizeSectorID(sectorID)
	ans, err := actor.CallProtoWith[*rpcpb.AllianceMgrLookupPlayerAnswer](
		allianceMgrService.actorManager,
		mgractor.AllianceMgrActorID{SectorID: sectorID},
		&rpcpb.AllianceMgrLookupPlayerAsk{PlayerId: playerID},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return 0
	}
	return ans.GetAllianceId()
}
