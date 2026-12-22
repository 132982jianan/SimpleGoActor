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
func (gameRpcImpl *GameRpcImpl) KickAccount(_ context.Context, ask *rpcpb.GameKickAccountAsk) (*rpcpb.GameKickAccountAnswer, error) {
	ok := gameRpcImpl.accountService.RequestKickAccount(ask.GetAccount(), ask.GetReason())
	return &rpcpb.GameKickAccountAnswer{Ok: ok}, nil
}

/*
功能: TransferPlayerIn 同构切服接收玩家全量快照（永久迁服 / 进 KvK / 离 KvK 返乡）
*/
func (gameRpcImpl *GameRpcImpl) TransferPlayerIn(_ context.Context, ask *rpcpb.GameTransferPlayerInAsk) (*rpcpb.GameTransferPlayerInAnswer, error) {
	return gameRpcImpl.slgTransferService.HandleTransferPlayerIn(ask)
}

/*
功能: SetCrossShadow 设置或解除本服主城跨服虚影保护态（CROSS_WAR_SHADOW）
*/
func (gameRpcImpl *GameRpcImpl) SetCrossShadow(_ context.Context, ask *rpcpb.GameSetCrossShadowAsk) (*rpcpb.GameSetCrossShadowAnswer, error) {
	ok := gameRpcImpl.slgWorldService.SetCityCrossShadow(ask.GetPlayerId(), ask.GetCrossShadow())
	return &rpcpb.GameSetCrossShadowAnswer{Ok: ok}, nil
}

/*
功能: ForceKvkReturn KvK 赛终批量节流强制返乡（Center -> game1001）
*/
func (gameRpcImpl *GameRpcImpl) ForceKvkReturn(_ context.Context, ask *rpcpb.GameForceKvkReturnAsk) (*rpcpb.GameForceKvkReturnAnswer, error) {
	return gameRpcImpl.slgTransferService.HandleForceKvkReturnBatch(ask)
}

/*
功能: PushClientMsg 向本节点指定在线玩家/多玩家/全服在线玩家下行推送客户端消息
*/
func (gameRpcImpl *GameRpcImpl) PushClientMsg(_ context.Context, ask *rpcpb.GamePushClientMsgAsk) (*rpcpb.GamePushClientMsgAnswer, error) {
	// 1. 按全服广播、指定玩家列表或单玩家分支推送消息并统计送达数
	var pushed int32
	if ask.GetBroadcast() {
		pushed = gameRpcImpl.playerService.BroadcastRawToOnlinePlayers(ask.GetMsgId(), ask.GetBody())
	} else if len(ask.GetPlayerIds()) > 0 {
		for _, pid := range ask.GetPlayerIds() {
			if gameRpcImpl.playerService.PushRawToPlayer(pid, ask.GetMsgId(), ask.GetBody()) {
				pushed++
			}
		}
	} else if ask.GetPlayerId() > 0 {
		if gameRpcImpl.playerService.PushRawToPlayer(ask.GetPlayerId(), ask.GetMsgId(), ask.GetBody()) {
			pushed = 1
		}
	}
	// 2. 返回本次推送成功覆盖的在线玩家数量
	return &rpcpb.GamePushClientMsgAnswer{Ok: true, PushedCount: pushed}, nil
}

/*
功能: AllianceNotify 接收独立联盟服主动通知（帮助减时 / 科技升级 / 入盟踢出），投递至玩家邮箱
*/
func (gameRpcImpl *GameRpcImpl) AllianceNotify(_ context.Context, ask *rpcpb.GameAllianceNotifyAsk) (*rpcpb.GameAllianceNotifyAnswer, error) {
	// 1. 校验目标玩家 ID 合法性
	if ask.GetPlayerId() <= 0 {
		return &rpcpb.GameAllianceNotifyAnswer{Ok: false}, nil
	}
	// 2. 将联盟服通知异步投递至对应 PlayerActor 邮箱串行生效
	_ = actor.PostProto(
		playeractor.PlayerActorID{PlayerID: ask.GetPlayerId()},
		&rpcpb.PlayerAllianceNotifyInternalAsk{
			EventType:       ask.GetEventType(),
			AllianceId:      ask.GetAllianceId(),
			AllianceTag:     ask.GetAllianceTag(),
			QueueId:         ask.GetQueueId(),
			HelpCount:       ask.GetHelpCount(),
			TechLevels:      ask.GetTechLevels(),
			Notice:          ask.GetNotice(),
			AlliancePushRaw: ask.GetAlliancePushRaw(),
		},
	)
	return &rpcpb.GameAllianceNotifyAnswer{Ok: true}, nil
}

/*
功能: SyncClockOffset 同步全局分布式逻辑时钟偏移，并向本服全部在线客户端广播最新时钟
*/
func (gameRpcImpl *GameRpcImpl) SyncClockOffset(_ context.Context, ask *rpcpb.GameSyncClockOffsetAsk) (*rpcpb.GameSyncClockOffsetAnswer, error) {
	// 1. 更新本进程全局逻辑时钟偏移量
	clock.SetOffsetMillis(ask.GetOffsetMs())
	nowMs := clock.NowMillis()
	// 2. 序列化时钟同步推送并广播给本服全部在线客户端
	if raw, err := proto.Marshal(&clientpb.ClockSyncPush{
		ServerTimeMs: nowMs,
		OffsetMs:     clock.OffsetMillis(),
	}); err == nil {
		gameRpcImpl.playerService.BroadcastRawToOnlinePlayers(int32(clientpb.MsgId_CLOCK_SYNC_PUSH), raw)
	}
	return &rpcpb.GameSyncClockOffsetAnswer{
		Ok:           true,
		ServerTimeMs: nowMs,
	}, nil
}

/*
功能: GetNodeStats 查询本游戏服实时运行指标（供 Portal /api/gm/cluster/status 监控展示）
*/
func (gameRpcImpl *GameRpcImpl) GetNodeStats(_ context.Context, _ *rpcpb.GameGetNodeStatsAsk) (*rpcpb.GameGetNodeStatsAnswer, error) {
	// 1. 统计本服数据库中的大地图实体总数与活跃行军部队数
	var objCount, troopCount int32
	if mongo.Db.DbSlgMapObj != nil {
		if n, err := mongo.Db.DbSlgMapObj.Count(mongo.All[db.DbSlgMapObj]()); err == nil {
			objCount = int32(n)
		}
	}
	if mongo.Db.DbSlgTroop != nil {
		if n, err := mongo.Db.DbSlgTroop.Count(mongo.All[db.DbSlgTroop]()); err == nil {
			troopCount = int32(n)
		}
	}
	// 2. 汇总节点基础信息、在线人数、活跃战局与集结数量并返回
	return &rpcpb.GameGetNodeStatsAnswer{
		ServerId:      gameRpcImpl.appConfig.Node.EffectiveServerID(),
		ServerMode:    gameRpcImpl.appConfig.Node.ServerMode,
		OnlinePlayers: gameRpcImpl.playerService.OnlineCount(),
		MapObjCount:   objCount,
		ActiveTroops:  troopCount,
		ActiveBattles: gameRpcImpl.slgBattleService.ActiveBattleCount(),
		ActiveRallies: gameRpcImpl.slgRallyService.ActiveRallyCount(),
		ServerTimeMs:  clock.NowMillis(),
	}, nil
}

/*
功能: GmGrantPlayer GM 给本服指定玩家发放资源/道具/兵力/体力（在线直接进 PlayerActor 邮箱实时推送，离线直写本服 db_player）
*/
func (gameRpcImpl *GameRpcImpl) GmGrantPlayer(_ context.Context, ask *rpcpb.GameGmGrantPlayerAsk) (*rpcpb.GameGmGrantPlayerAnswer, error) {
	playerID := ask.GetPlayerId()
	if playerID <= 0 && strings.TrimSpace(ask.GetAccount()) != "" && mongo.Db.DbPlayer != nil {
		dbPlayerSchema := mongo.Schema[db.DbPlayer]()
		doc, err := mongo.Db.DbPlayer.FindFirst(mongo.Eq(dbPlayerSchema, &dbPlayerSchema.Account, strings.TrimSpace(ask.GetAccount())))
		if err == nil && doc != nil {
			playerID = doc.PlayerID
		}
	}
	if playerID <= 0 {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: "player not found on this server"}, nil
	}

	// 1. 尝试显式调用在线 PlayerActor 邮箱实时发奖
	ans, err := actor.CallProto[*rpcpb.PlayerGmGrantInternalAnswer](
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerGmGrantInternalAsk{
			Items:      ask.GetItems(),
			Troops:     ask.GetTroops(),
			AddStamina: ask.GetAddStamina(),
		},
	)
	if err == nil && ans != nil && ans.GetOk() {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: true, Message: fmt.Sprintf("granted online player %d", playerID)}, nil
	}

	// 2. 离线兜底：直接读写本服 db_player
	if mongo.Db.DbPlayer == nil {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: "db unavailable"}, nil
	}
	doc, err := mongo.Db.DbPlayer.FindOne(playerID)
	if err != nil || doc == nil {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: "player doc not found"}, nil
	}
	player := model.WrapPlayerDoc(doc)
	for itemID, cnt := range ask.GetItems() {
		if cnt > 0 {
			player.AddItem(itemID, cnt)
		}
	}
	for unitID, cnt := range ask.GetTroops() {
		if cnt > 0 {
			player.Doc.SlgData.IdleTroops[unitID] += cnt
		}
	}
	if ask.GetAddStamina() > 0 {
		player.Doc.SlgData.Stamina += ask.GetAddStamina()
	}
	player.RecalcAllAttrs()
	player.Doc.UpdatedAt = clock.NowMillis()
	if err := mongo.Db.DbPlayer.Replace(player.Doc.PlayerID, player.Doc); err != nil {
		return &rpcpb.GameGmGrantPlayerAnswer{Ok: false, Message: err.Error()}, nil
	}
	return &rpcpb.GameGmGrantPlayerAnswer{Ok: true, Message: fmt.Sprintf("granted offline player %d", playerID)}, nil
}
