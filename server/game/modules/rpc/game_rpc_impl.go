package rpc

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/account"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/model"
	"simplegoactor/server/game/modules/slgbattle"
	"simplegoactor/server/game/modules/slgrally"
	"simplegoactor/server/game/modules/slgtransfer"
	"simplegoactor/server/game/modules/slgworld"
)

/*
Game 逻辑服对外跨进程 gRPC 服务实现（常规服 game1/game2 与 KvK 战场服 game1001 完全同构复用）
*/
type GameRpcImpl struct {
	rpcpb.UnimplementedGameRpcServiceServer                                 //gRPC 生成的默认未实现游戏服接口内嵌基类
	appConfig                               *config.AppConfig               `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	accountService                          *account.AccountService         `inject:""` //在 AccountActor 邮箱内串行处理账号登录认证与跨服顶号
	playerService                           *player.PlayerService           `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	slgWorldService                         *slgworld.SlgWorldService       `inject:""` //协调大地图落城、摘城、迁城、视口订阅、出征与部队召回
	slgBattleService                        *slgbattle.SlgBattleService     `inject:""` //调度实时战斗引擎创建战局、增援入团、撤军与 2Hz/1Hz 节拍
	slgRallyService                         *slgrally.SlgRallyService       `inject:""` //调度联盟集结房间创建、加入、解散退兵与到期发车
	slgTransferService                      *slgtransfer.SlgTransferService `inject:""` //处理永久迁服、KvK 跨服进出与目标服接档签发 Token 流程
}

/*
功能: RegisterGRPC 自动挂载 GameRpcService 到节点 gRPC Server
*/
func (gameRpcImpl *GameRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterGameRpcServiceServer(grpcServer, gameRpcImpl)
}

/*
功能: KickAccount 跨服同账号互踢（确保旧服刷盘并关闭连接）
*/
func (gameRpcImpl *GameRpcImpl) KickAccount(_ context.Context, gameKickAccountAsk *rpcpb.GameKickAccountAsk) (*rpcpb.GameKickAccountAnswer, error) {
	ok := gameRpcImpl.accountService.CallAccountActorKick(gameKickAccountAsk.GetAccount(), gameKickAccountAsk.GetReason())
	return &rpcpb.GameKickAccountAnswer{Ok: ok}, nil
}

/*
功能: TransferPlayerIn 同构切服接收玩家全量快照（永久迁服 / 进 KvK / 离 KvK 返乡）
*/
func (gameRpcImpl *GameRpcImpl) TransferPlayerIn(_ context.Context, gameTransferPlayerInAsk *rpcpb.GameTransferPlayerInAsk) (*rpcpb.GameTransferPlayerInAnswer, error) {
	return gameRpcImpl.slgTransferService.HandleTransferPlayerIn(gameTransferPlayerInAsk)
}

/*
功能: SetCrossShadow 设置或解除本服主城跨服虚影保护态（CROSS_WAR_SHADOW）
*/
func (gameRpcImpl *GameRpcImpl) SetCrossShadow(_ context.Context, gameSetCrossShadowAsk *rpcpb.GameSetCrossShadowAsk) (*rpcpb.GameSetCrossShadowAnswer, error) {
	ok := gameRpcImpl.slgWorldService.CallSlgMapActorSetCityShadow(gameSetCrossShadowAsk.GetPlayerId(), gameSetCrossShadowAsk.GetCrossShadow())
	return &rpcpb.GameSetCrossShadowAnswer{Ok: ok}, nil
}

/*
功能: ForceKvkReturn KvK 赛终批量节流强制返乡（Center -> game1001）
*/
func (gameRpcImpl *GameRpcImpl) ForceKvkReturn(_ context.Context, gameForceKvkReturnAsk *rpcpb.GameForceKvkReturnAsk) (*rpcpb.GameForceKvkReturnAnswer, error) {
	return gameRpcImpl.slgTransferService.HandleForceKvkReturnBatch(gameForceKvkReturnAsk)
}

/*
功能: PushClientMsg 向本节点指定在线玩家/多玩家/全服在线玩家下行推送客户端消息
*/
func (gameRpcImpl *GameRpcImpl) PushClientMsg(_ context.Context, gamePushClientMsgAsk *rpcpb.GamePushClientMsgAsk) (*rpcpb.GamePushClientMsgAnswer, error) {
	// 1. 按全服广播、指定玩家列表或单玩家分支推送消息并统计送达数
	var pushedCount int32
	if gamePushClientMsgAsk.GetBroadcast() {
		pushedCount = gameRpcImpl.playerService.BroadcastPlayerActorPushRaw(gamePushClientMsgAsk.GetMsgId(), gamePushClientMsgAsk.GetBody())
	} else if len(gamePushClientMsgAsk.GetPlayerIds()) > 0 {
		for _, playerID := range gamePushClientMsgAsk.GetPlayerIds() {
			if gameRpcImpl.playerService.PostPlayerActorPushRaw(playerID, gamePushClientMsgAsk.GetMsgId(), gamePushClientMsgAsk.GetBody()) {
				pushedCount++
			}
		}
	} else if gamePushClientMsgAsk.GetPlayerId() > 0 {
		if gameRpcImpl.playerService.PostPlayerActorPushRaw(gamePushClientMsgAsk.GetPlayerId(), gamePushClientMsgAsk.GetMsgId(), gamePushClientMsgAsk.GetBody()) {
			pushedCount = 1
		}
	}
	// 2. 返回本次推送成功覆盖的在线玩家数量
	return &rpcpb.GamePushClientMsgAnswer{Ok: true, PushedCount: pushedCount}, nil
}

/*
功能: AllianceNotify 接收独立联盟服主动通知（帮助减时 / 科技升级 / 入盟踢出），投递至玩家邮箱
*/
func (gameRpcImpl *GameRpcImpl) AllianceNotify(_ context.Context, gameAllianceNotifyAsk *rpcpb.GameAllianceNotifyAsk) (*rpcpb.GameAllianceNotifyAnswer, error) {
	// 1. 校验目标玩家 ID 合法性
	if gameAllianceNotifyAsk.GetPlayerId() <= 0 {
		return &rpcpb.GameAllianceNotifyAnswer{Ok: false}, nil
	}
	// 2. 将联盟服通知异步投递至对应 PlayerActor 邮箱串行生效
	_ = actor.PostProto(
		playeractor.PlayerActorID{PlayerID: gameAllianceNotifyAsk.GetPlayerId()},
		&rpcpb.PlayerAllianceNotifyInternalAsk{
			EventType:       gameAllianceNotifyAsk.GetEventType(),
			AllianceId:      gameAllianceNotifyAsk.GetAllianceId(),
			AllianceTag:     gameAllianceNotifyAsk.GetAllianceTag(),
			QueueId:         gameAllianceNotifyAsk.GetQueueId(),
			HelpCount:       gameAllianceNotifyAsk.GetHelpCount(),
			TechLevels:      gameAllianceNotifyAsk.GetTechLevels(),
			Notice:          gameAllianceNotifyAsk.GetNotice(),
			AlliancePushRaw: gameAllianceNotifyAsk.GetAlliancePushRaw(),
		},
	)
	return &rpcpb.GameAllianceNotifyAnswer{Ok: true}, nil
}

/*
功能: SyncClockOffset 同步全局分布式逻辑时钟偏移，并向本服全部在线客户端广播最新时钟
*/
func (gameRpcImpl *GameRpcImpl) SyncClockOffset(_ context.Context, gameSyncClockOffsetAsk *rpcpb.GameSyncClockOffsetAsk) (*rpcpb.GameSyncClockOffsetAnswer, error) {
	// 1. 更新本进程全局逻辑时钟偏移量
	clock.SetOffsetMillis(gameSyncClockOffsetAsk.GetOffsetMs())
	nowMillis := clock.NowMillis()
	// 2. 序列化时钟同步推送并广播给本服全部在线客户端
	if payloadBytes, err := proto.Marshal(&clientpb.ClockSyncPush{
		ServerTimeMs: nowMillis,
		OffsetMs:     clock.OffsetMillis(),
	}); err == nil {
		gameRpcImpl.playerService.BroadcastPlayerActorPushRaw(int32(clientpb.MsgId_CLOCK_SYNC_PUSH), payloadBytes)
	}
	return &rpcpb.GameSyncClockOffsetAnswer{
		Ok:           true,
		ServerTimeMs: nowMillis,
	}, nil
}

/*
功能: GetNodeStats 查询本游戏服实时运行指标（供 Portal /api/gm/cluster/status 监控展示）
*/
func (gameRpcImpl *GameRpcImpl) GetNodeStats(_ context.Context, _ *rpcpb.GameGetNodeStatsAsk) (*rpcpb.GameGetNodeStatsAnswer, error) {
	// 1. 统计本服数据库中的大地图实体总数与活跃行军部队数
	var mapObjectCount, troopCount int32
	if mongo.Db.DbSlgMapObj != nil {
		if count, err := mongo.Db.DbSlgMapObj.Count(mongo.All[db.DbSlgMapObj]()); err == nil {
			mapObjectCount = int32(count)
		}
	}
	if mongo.Db.DbSlgTroop != nil {
		if count, err := mongo.Db.DbSlgTroop.Count(mongo.All[db.DbSlgTroop]()); err == nil {
			troopCount = int32(count)
		}
	}
	// 2. 汇总节点基础信息、在线人数、活跃战局与集结数量并返回
	return &rpcpb.GameGetNodeStatsAnswer{
		ServerId:      gameRpcImpl.appConfig.Node.EffectiveServerID(),
		ServerMode:    gameRpcImpl.appConfig.Node.ServerMode,
		OnlinePlayers: gameRpcImpl.playerService.OnlineCount(),
		MapObjCount:   mapObjectCount,
		ActiveTroops:  troopCount,
		ActiveBattles: gameRpcImpl.slgBattleService.ActiveBattleCount(),
		ActiveRallies: gameRpcImpl.slgRallyService.ActiveRallyCount(),
		ServerTimeMs:  clock.NowMillis(),
	}, nil
}

/*
功能: GmGrantPlayer GM 给本服指定玩家发放资源/道具/兵力/体力（在线直接进 PlayerActor 邮箱实时推送，离线直写本服 db_player）
*/
func (gameRpcImpl *GameRpcImpl) GmGrantPlayer(_ context.Context, gameGmGrantPlayerAsk *rpcpb.GameGmGrantPlayerAsk) (*rpcpb.GameGmGrantPlayerAnswer, error) {
	playerID := gameGmGrantPlayerAsk.GetPlayerId()
	if playerID <= 0 && strings.TrimSpace(gameGmGrantPlayerAsk.GetAccount()) != "" && mongo.Db.DbPlayer != nil {
		dbPlayerSchema := mongo.Schema[db.DbPlayer]()
		playerDoc, err := mongo.Db.DbPlayer.FindFirst(mongo.Eq(dbPlayerSchema, &dbPlayerSchema.Account, strings.TrimSpace(gameGmGrantPlayerAsk.GetAccount())))
		if err == nil && playerDoc != nil {
			playerID = playerDoc.PlayerID
		}
	}
	if playerID <= 0 {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: "player not found on this server"}, nil
	}

	// 1. 尝试显式调用在线 PlayerActor 邮箱实时发奖
	playerGmGrantAnswer, err := actor.CallProto[*rpcpb.PlayerGmGrantInternalAnswer](
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerGmGrantInternalAsk{
			Items:      gameGmGrantPlayerAsk.GetItems(),
			Troops:     gameGmGrantPlayerAsk.GetTroops(),
			AddStamina: gameGmGrantPlayerAsk.GetAddStamina(),
		},
	)
	if err == nil && playerGmGrantAnswer != nil && playerGmGrantAnswer.GetOk() {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: true, Message: fmt.Sprintf("granted online player %d", playerID)}, nil
	}

	// 2. 离线兜底：直接读写本服 db_player
	if mongo.Db.DbPlayer == nil {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: "db unavailable"}, nil
	}
	playerDoc, err := mongo.Db.DbPlayer.FindOne(playerID)
	if err != nil || playerDoc == nil {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: "player doc not found"}, nil
	}
	playerModel := model.WrapPlayerDoc(playerDoc)
	for itemID, count := range gameGmGrantPlayerAsk.GetItems() {
		if count > 0 {
			playerModel.AddItem(itemID, count)
		}
	}
	for unitID, count := range gameGmGrantPlayerAsk.GetTroops() {
		if count > 0 {
			playerModel.Doc.SlgData.IdleTroops[unitID] += count
		}
	}
	if gameGmGrantPlayerAsk.GetAddStamina() > 0 {
		playerModel.Doc.SlgData.Stamina += gameGmGrantPlayerAsk.GetAddStamina()
	}
	playerModel.RecalcAllAttrs()
	playerModel.Doc.UpdatedAt = clock.NowMillis()
	if err := mongo.Db.DbPlayer.Replace(playerModel.Doc.PlayerID, playerModel.Doc); err != nil {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: err.Error()}, nil
	}
	return &rpcpb.GameGmGrantPlayerAnswer{Ok: true, Message: fmt.Sprintf("granted offline player %d", playerID)}, nil
}

/*
功能: GmGetPlayerSummary 查询本服指定玩家完整摘要信息（供 Insight 运维后台跨服只读）
*/
func (gameRpcImpl *GameRpcImpl) GmGetPlayerSummary(_ context.Context, gameGmGetPlayerSummaryAsk *rpcpb.GameGmGetPlayerSummaryAsk) (*rpcpb.GameGmGetPlayerSummaryAnswer, error) {
	// 1. 校验单服玩家集合句柄可用并按 PlayerID 或 Account 定位玩家主档
	if mongo.Db.DbPlayer == nil {
		return &rpcpb.GameGmGetPlayerSummaryAnswer{Ok: false, Message: "player db unavailable"}, nil
	}
	var playerDoc *db.DbPlayer
	var err error
	if gameGmGetPlayerSummaryAsk.GetPlayerId() > 0 {
		playerDoc, err = mongo.Db.DbPlayer.FindOne(gameGmGetPlayerSummaryAsk.GetPlayerId())
	} else if trimmedAccount := strings.TrimSpace(gameGmGetPlayerSummaryAsk.GetAccount()); trimmedAccount != "" {
		dbPlayerSchema := mongo.Schema[db.DbPlayer]()
		playerDoc, err = mongo.Db.DbPlayer.FindFirst(mongo.Eq(dbPlayerSchema, &dbPlayerSchema.Account, trimmedAccount))
	} else {
		return &rpcpb.GameGmGetPlayerSummaryAnswer{Ok: false, Message: "playerId or account is required"}, nil
	}
	if err != nil {
		return &rpcpb.GameGmGetPlayerSummaryAnswer{Ok: false, Message: err.Error()}, nil
	}
	if playerDoc == nil {
		return &rpcpb.GameGmGetPlayerSummaryAnswer{Ok: false, Message: "player not found on this server"}, nil
	}

	// 2. 组装角色实时摘要、主城坐标、资源与兵力快照返回
	playerModel := model.WrapPlayerDoc(playerDoc)
	cityX := playerDoc.SlgCityX
	cityY := playerDoc.SlgCityY
	if playerDoc.InCrossServer > 0 && playerDoc.CrossCityObjID > 0 {
		cityX = playerDoc.CrossCityX
		cityY = playerDoc.CrossCityY
	}
	copiedItems := make(map[int32]int64, len(playerDoc.Items))
	for itemID, itemCount := range playerDoc.Items {
		copiedItems[itemID] = itemCount
	}
	copiedTroops := make(map[int32]int32, len(playerDoc.SlgData.IdleTroops))
	for unitID, unitCount := range playerDoc.SlgData.IdleTroops {
		copiedTroops[unitID] = unitCount
	}
	return &rpcpb.GameGmGetPlayerSummaryAnswer{
		Ok:              true,
		PlayerId:        playerDoc.PlayerID,
		Account:         playerDoc.Account,
		Nickname:        playerDoc.Nickname,
		HomeSectorId:    playerDoc.HomeSectorID,
		CurrentServerId: playerDoc.CurrentServerID,
		InCrossServer:   playerDoc.InCrossServer,
		Online:          gameRpcImpl.playerService.IsPlayerOnline(playerDoc.PlayerID),
		CastleLevel:     playerModel.CastleLevel(),
		Power:           playerDoc.SlgData.Power,
		AllianceId:      playerDoc.AllianceID,
		AllianceTag:     playerDoc.AllianceTag,
		CityX:           cityX,
		CityY:           cityY,
		Stamina:         playerDoc.SlgData.Stamina,
		UpdatedAt:       playerDoc.UpdatedAt,
		Items:           copiedItems,
		IdleTroops:      copiedTroops,
	}, nil
}
