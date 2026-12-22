package rpc

import (
	"context"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/center/modules/chat"
	"simplegoactor/server/center/modules/mail"
	"simplegoactor/server/center/modules/rank"
	"simplegoactor/server/center/modules/slgkvk"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	commonrpc "simplegoactor/server/common/rpc"
)

const globalClockDocID = "cluster_clock"

/*
Center 跨服协调服对外 gRPC 服务实现（含全局逻辑时钟持久化与集群广播）
*/
type CenterRpcImpl struct {
	rpcpb.UnimplementedCenterRpcServiceServer //gRPC 生成的默认未实现中心服接口内嵌基类

	slgKvkService *slgkvk.SlgKvkService `inject:""` //协调 KvK 赛季 5 阶段流转、积分统计与节流返乡
	mailService   *mail.MailService     `inject:""` //处理玩家跨服邮件发送、查询、已读、领奖与删除
	chatService   *chat.ChatService     `inject:""` //处理跨服战区聊天与联盟跨服成员消息转发
	rankService   *rank.RankService     `inject:""` //维护 KvK 跨服个人、联盟与区服内存跳表三榜
}

/*
功能: Name 实现 lifecycle.IService 以便启动时加载持久化的逻辑时钟偏移
*/
func (centerRpcImpl *CenterRpcImpl) Name() string { return "CenterClockBootstrap" }

/*
功能: Init 从 global.db_global_clock 恢复上次持久化的逻辑时钟偏移
*/
func (centerRpcImpl *CenterRpcImpl) Init() error {
	if mongo.Db.DbGlobalClock != nil {
		if globalClockDoc, err := mongo.Db.DbGlobalClock.FindOne(globalClockDocID); err == nil && globalClockDoc != nil {
			clock.SetOffsetMillis(globalClockDoc.OffsetMillis)
			slog.Info("restored distributed logical clock offset", "offsetMs", globalClockDoc.OffsetMillis)
		}
	}
	return nil
}

/*
功能: Start 启动服务（空实现）
*/
func (centerRpcImpl *CenterRpcImpl) Start() error { return nil }

/*
功能: Stop 停止服务（空实现）
*/
func (centerRpcImpl *CenterRpcImpl) Stop() error { return nil }

/*
功能: RegisterGRPC 自动挂载 CenterRpcService 到 GRPCServer
*/
func (centerRpcImpl *CenterRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterCenterRpcServiceServer(grpcServer, centerRpcImpl)
}

/*
功能: KvkGetInfo 查询当前 KvK 赛季阶段与阵营积分
*/
func (centerRpcImpl *CenterRpcImpl) KvkGetInfo(_ context.Context, centerKvkGetInfoAsk *rpcpb.CenterKvkGetInfoAsk) (*rpcpb.CenterKvkGetInfoAnswer, error) {
	return centerRpcImpl.slgKvkService.CallSlgKvkSupervisorActorGetInfo(centerKvkGetInfoAsk.GetPlayerId())
}

/*
功能: KvkReportScore 上报 KvK 个人、联盟与阵营积分
*/
func (centerRpcImpl *CenterRpcImpl) KvkReportScore(_ context.Context, centerKvkReportScoreAsk *rpcpb.CenterKvkReportScoreAsk) (*rpcpb.CenterKvkReportScoreAnswer, error) {
	totalScore, err := centerRpcImpl.rankService.CallRankActorAddScore(centerKvkReportScoreAsk)
	if err != nil {
		return &rpcpb.CenterKvkReportScoreAnswer{Ok: false}, nil
	}
	return &rpcpb.CenterKvkReportScoreAnswer{Ok: true, TotalScore: totalScore}, nil
}

/*
功能: KvkAdminAdvancePhase GM 推进或切换 KvK 赛程阶段
*/
func (centerRpcImpl *CenterRpcImpl) KvkAdminAdvancePhase(_ context.Context, centerKvkAdminAdvanceAsk *rpcpb.CenterKvkAdminAdvanceAsk) (*rpcpb.CenterKvkAdminAdvanceAnswer, error) {
	return centerRpcImpl.slgKvkService.CallSlgKvkSupervisorActorAdvancePhase(centerKvkAdminAdvanceAsk.GetTargetPhase())
}

/*
功能: SendMail 发送跨服战报、侦查、采集或系统邮件
*/
func (centerRpcImpl *CenterRpcImpl) SendMail(_ context.Context, centerSendMailAsk *rpcpb.CenterSendMailAsk) (*rpcpb.CenterSendMailAnswer, error) {
	return centerRpcImpl.mailService.CallMailActorSend(centerSendMailAsk)
}

/*
功能: ListMail 查询玩家跨服邮箱列表
*/
func (centerRpcImpl *CenterRpcImpl) ListMail(_ context.Context, centerListMailAsk *rpcpb.CenterListMailAsk) (*rpcpb.CenterListMailAnswer, error) {
	return centerRpcImpl.mailService.CallMailActorList(centerListMailAsk)
}

/*
功能: ReadMail 标记邮件已读
*/
func (centerRpcImpl *CenterRpcImpl) ReadMail(_ context.Context, centerReadMailAsk *rpcpb.CenterReadMailAsk) (*rpcpb.CenterReadMailAnswer, error) {
	return centerRpcImpl.mailService.CallMailActorRead(centerReadMailAsk)
}

/*
功能: ClaimMail 幂等核销并返回待发放邮件附件
*/
func (centerRpcImpl *CenterRpcImpl) ClaimMail(_ context.Context, centerClaimMailAsk *rpcpb.CenterClaimMailAsk) (*rpcpb.CenterClaimMailAnswer, error) {
	return centerRpcImpl.mailService.CallMailActorClaim(centerClaimMailAsk)
}

/*
功能: DeleteMail 删除指定邮件或批量清理已读邮件
*/
func (centerRpcImpl *CenterRpcImpl) DeleteMail(_ context.Context, centerDeleteMailAsk *rpcpb.CenterDeleteMailAsk) (*rpcpb.CenterDeleteMailAnswer, error) {
	return centerRpcImpl.mailService.CallMailActorDelete(centerDeleteMailAsk)
}

/*
功能: CrossChatSend 发送跨服战区或跨服联盟聊天消息
*/
func (centerRpcImpl *CenterRpcImpl) CrossChatSend(_ context.Context, centerCrossChatSendAsk *rpcpb.CenterCrossChatSendAsk) (*rpcpb.CenterCrossChatSendAnswer, error) {
	return centerRpcImpl.chatService.CallChatActorSend(centerCrossChatSendAsk)
}

/*
功能: CrossChatHistory 查询跨服战区或联盟聊天历史
*/
func (centerRpcImpl *CenterRpcImpl) CrossChatHistory(_ context.Context, centerCrossChatHistoryAsk *rpcpb.CenterCrossChatHistoryAsk) (*rpcpb.CenterCrossChatHistoryAnswer, error) {
	return centerRpcImpl.chatService.CallChatActorHistory(centerCrossChatHistoryAsk)
}

/*
功能: CrossRankQuery 查询 KvK 跨服跳表三榜
*/
func (centerRpcImpl *CenterRpcImpl) CrossRankQuery(_ context.Context, centerCrossRankQueryAsk *rpcpb.CenterCrossRankQueryAsk) (*rpcpb.CenterCrossRankQueryAnswer, error) {
	return centerRpcImpl.rankService.CallRankActorQuery(centerCrossRankQueryAsk)
}

/*
功能: SyncClockAdvance 快进或重置全集群分布式逻辑时钟，持久化至 MongoDB 并广播给全部 game / alliance 节点及在线客户端
*/
func (centerRpcImpl *CenterRpcImpl) SyncClockAdvance(_ context.Context, centerSyncClockAdvanceAsk *rpcpb.CenterSyncClockAdvanceAsk) (*rpcpb.CenterSyncClockAdvanceAnswer, error) {
	// 1. 重置或推进本地逻辑时钟偏移并持久化至全局时钟表
	var newOffset int64
	if centerSyncClockAdvanceAsk.GetResetZero() {
		clock.Reset()
		newOffset = 0
	} else {
		newOffset = clock.AdvanceMillis(centerSyncClockAdvanceAsk.GetDeltaMs())
	}
	nowMillis := clock.NowMillis()
	if mongo.Db.DbGlobalClock != nil {
		_ = mongo.Db.DbGlobalClock.Replace(globalClockDocID, &db.DbGlobalClock{
			ID:           globalClockDocID,
			OffsetMillis: newOffset,
			UpdatedAt:    nowMillis,
		})
	}

	// 2. 广播给全集群所有在线 game 和 alliance 节点（含 alliance1~alliance4）
	commonrpc.BroadcastGames(rpcpb.GameRpcServiceClient.SyncClockOffset, &rpcpb.GameSyncClockOffsetAsk{
		OffsetMs: newOffset,
	})
	commonrpc.BroadcastAlliances(rpcpb.AllianceRpcServiceClient.SyncClockOffset, &rpcpb.AllianceRpcSyncClockAsk{
		OffsetMs: newOffset,
	})

	// 3. 同步广播给全部在线玩家客户端刷新倒计时并返回最新逻辑时间
	clockSyncPushBytes, _ := proto.Marshal(&clientpb.ClockSyncPush{
		ServerTimeMs: nowMillis,
		OffsetMs:     newOffset,
	})
	commonrpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
		Broadcast: true,
		MsgId:     int32(clientpb.MsgId_CLOCK_SYNC_PUSH),
		Body:      clockSyncPushBytes,
	})

	slog.Info("cluster logical clock synced", "offsetMs", newOffset, "serverTimeMs", nowMillis)
	return &rpcpb.CenterSyncClockAdvanceAnswer{
		Ok:           true,
		OffsetMs:     newOffset,
		ServerTimeMs: nowMillis,
	}, nil
}

/*
功能: GetClockOffset 获取当前全局逻辑时钟偏移与逻辑时间
*/
func (centerRpcImpl *CenterRpcImpl) GetClockOffset(_ context.Context, _ *rpcpb.CenterGetClockOffsetAsk) (*rpcpb.CenterGetClockOffsetAnswer, error) {
	return &rpcpb.CenterGetClockOffsetAnswer{
		OffsetMs:     clock.OffsetMillis(),
		ServerTimeMs: clock.NowMillis(),
	}, nil
}

/*
功能: NotifyPlayerMigrated 记录玩家完成永久迁服事件
*/
func (centerRpcImpl *CenterRpcImpl) NotifyPlayerMigrated(_ context.Context, centerNotifyMigratedAsk *rpcpb.CenterNotifyMigratedAsk) (*rpcpb.CenterNotifyMigratedAnswer, error) {
	slog.Info("player permanent server migration recorded",
		"playerId", centerNotifyMigratedAsk.GetPlayerId(),
		"fromSector", centerNotifyMigratedAsk.GetFromSector(),
		"toSector", centerNotifyMigratedAsk.GetToSector(),
	)
	return &rpcpb.CenterNotifyMigratedAnswer{Ok: true}, nil
}
