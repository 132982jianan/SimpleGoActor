package rpc

import (
	"context"

	"google.golang.org/grpc"

	"simplegoactor/server/alliance/modules/alliance"
	"simplegoactor/server/alliance/modules/alliancemgr"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
独立联盟服对外 gRPC 服务实现（自动挂载到 GRPCServer，支持多联盟服水平分片负载均衡）
*/
type AllianceRpcImpl struct {
	rpcpb.UnimplementedAllianceRpcServiceServer //gRPC 生成的默认未实现联盟服接口内嵌基类

	allianceMgrService *alliancemgr.AllianceMgrService `inject:""` //查询单区服联盟列表
	allianceService    *alliance.AllianceService       `inject:""` //处理单联盟创建、详情、审批、帮助、科技与领地等业务
}

/*
功能: RegisterGRPC 自动挂载 AllianceRpcService 到节点 GRPCServer
*/
func (allianceRpcImpl *AllianceRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterAllianceRpcServiceServer(grpcServer, allianceRpcImpl)
}

/*
功能: ListAlliances 查询本服联盟列表
*/
func (allianceRpcImpl *AllianceRpcImpl) ListAlliances(_ context.Context, allianceRpcListAsk *rpcpb.AllianceRpcListAsk) (*rpcpb.AllianceRpcListAnswer, error) {
	return allianceRpcImpl.allianceMgrService.CallAllianceMgrActorList(allianceRpcListAsk)
}

/*
功能: GetAllianceDetail 查询联盟完整详情
*/
func (allianceRpcImpl *AllianceRpcImpl) GetAllianceDetail(_ context.Context, allianceRpcDetailAsk *rpcpb.AllianceRpcDetailAsk) (*rpcpb.AllianceRpcDetailAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorGetDetail(allianceRpcDetailAsk)
}

/*
功能: CreateAlliance 创建本服联盟
*/
func (allianceRpcImpl *AllianceRpcImpl) CreateAlliance(_ context.Context, allianceRpcCreateAsk *rpcpb.AllianceRpcCreateAsk) (*rpcpb.AllianceRpcCreateAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorInitNew(allianceRpcCreateAsk)
}

/*
功能: ApplyAlliance 申请加入指定联盟
*/
func (allianceRpcImpl *AllianceRpcImpl) ApplyAlliance(_ context.Context, allianceRpcApplyAsk *rpcpb.AllianceRpcApplyAsk) (*rpcpb.AllianceRpcApplyAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorApply(allianceRpcApplyAsk)
}

/*
功能: ApproveApply 审批入盟申请
*/
func (allianceRpcImpl *AllianceRpcImpl) ApproveApply(_ context.Context, allianceRpcApproveAsk *rpcpb.AllianceRpcApproveAsk) (*rpcpb.AllianceRpcApproveAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorApprove(allianceRpcApproveAsk)
}

/*
功能: LeaveOrKick 主动退盟或踢出成员
*/
func (allianceRpcImpl *AllianceRpcImpl) LeaveOrKick(_ context.Context, allianceRpcLeaveKickAsk *rpcpb.AllianceRpcLeaveKickAsk) (*rpcpb.AllianceRpcLeaveKickAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorLeaveOrKick(allianceRpcLeaveKickAsk)
}

/*
功能: SetMemberRank 调整成员职级或官职
*/
func (allianceRpcImpl *AllianceRpcImpl) SetMemberRank(_ context.Context, allianceRpcSetRankAsk *rpcpb.AllianceRpcSetRankAsk) (*rpcpb.AllianceRpcSetRankAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorSetRank(allianceRpcSetRankAsk)
}

/*
功能: ListHelp 查询盟友待帮助队列列表
*/
func (allianceRpcImpl *AllianceRpcImpl) ListHelp(_ context.Context, allianceRpcHelpListAsk *rpcpb.AllianceRpcHelpListAsk) (*rpcpb.AllianceRpcHelpListAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorListHelp(allianceRpcHelpListAsk)
}

/*
功能: RequestHelp 发布己方队列联盟求助
*/
func (allianceRpcImpl *AllianceRpcImpl) RequestHelp(_ context.Context, allianceRpcHelpRequestAsk *rpcpb.AllianceRpcHelpRequestAsk) (*rpcpb.AllianceRpcHelpRequestAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorRequestHelp(allianceRpcHelpRequestAsk)
}

/*
功能: ClickHelpAll 一键帮助全部盟友并主动推送减时
*/
func (allianceRpcImpl *AllianceRpcImpl) ClickHelpAll(_ context.Context, allianceRpcHelpClickAsk *rpcpb.AllianceRpcHelpClickAsk) (*rpcpb.AllianceRpcHelpClickAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorClickHelpAll(allianceRpcHelpClickAsk)
}

/*
功能: DonateTech 联盟科技捐献并在升级时推送全盟
*/
func (allianceRpcImpl *AllianceRpcImpl) DonateTech(_ context.Context, allianceRpcTechDonateAsk *rpcpb.AllianceRpcTechDonateAsk) (*rpcpb.AllianceRpcTechDonateAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorDonateTech(allianceRpcTechDonateAsk)
}

/*
功能: ReserveTerritory 预占或释放联盟领地旗帜配额
*/
func (allianceRpcImpl *AllianceRpcImpl) ReserveTerritory(_ context.Context, allianceRpcReserveTerritoryAsk *rpcpb.AllianceRpcReserveTerritoryAsk) (*rpcpb.AllianceRpcReserveTerritoryAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorReserveTerritory(allianceRpcReserveTerritoryAsk)
}

/*
功能: UpdateMemberServer 同步成员当前所在游戏服、在线状态与战力
*/
func (allianceRpcImpl *AllianceRpcImpl) UpdateMemberServer(_ context.Context, allianceRpcUpdateMemberServerAsk *rpcpb.AllianceRpcUpdateMemberServerAsk) (*rpcpb.AllianceRpcUpdateMemberServerAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorUpdateMemberServer(allianceRpcUpdateMemberServerAsk)
}

/*
功能: GetPlayerAlliance 查询玩家所属联盟简要信息与科技等级
*/
func (allianceRpcImpl *AllianceRpcImpl) GetPlayerAlliance(_ context.Context, allianceRpcGetPlayerAllianceAsk *rpcpb.AllianceRpcGetPlayerAllianceAsk) (*rpcpb.AllianceRpcGetPlayerAllianceAnswer, error) {
	return allianceRpcImpl.allianceService.CallAllianceActorGetPlayerInfo(allianceRpcGetPlayerAllianceAsk)
}

/*
功能: SyncClockOffset 同步分布式逻辑时钟偏移
*/
func (allianceRpcImpl *AllianceRpcImpl) SyncClockOffset(_ context.Context, allianceRpcSyncClockAsk *rpcpb.AllianceRpcSyncClockAsk) (*rpcpb.AllianceRpcSyncClockAnswer, error) {
	clock.SetOffsetMillis(allianceRpcSyncClockAsk.GetOffsetMs())
	return &rpcpb.AllianceRpcSyncClockAnswer{Ok: true}, nil
}
