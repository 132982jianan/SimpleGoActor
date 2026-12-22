package slgworld

import (
	"encoding/json"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	battlemgr "simplegoactor/server/game/modules/slgbattle/manager"
	rallymgr "simplegoactor/server/game/modules/slgrally/manager"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/manager"
)

/*
SLG 大地图领域对外唯一服务入口（管理单一 SlgMapActor，并实现 WorldCityHooks / BattleMapCallback / RallyLaunchCallback）
*/
type SlgWorldService struct {
	appConfig             *config.AppConfig              `inject:""` //读取当前节点配置、业务服号与运行模式
	idService             *id.IDService                  `inject:""` //为联盟集结发车大军分配全局唯一部队 ID
	slgMapProtoManager    *manager.SlgMapProtoManager    `inject:""` //大地图客户端视图组装器（保留供依赖树可见）
	slgMapPersistManager  *manager.SlgMapPersistManager  `inject:""` //管理大地图实体与部队 LF 风格纯内存错峰分页 BulkWrite 异步落盘
	slgMapManager         *manager.SlgMapManager         `inject:""` //执行 SlgMapActor 内静态实体、主城、AOI 与持久化逻辑
	slgMapMarchManager    *manager.SlgMapMarchManager    `inject:""` //执行 SlgMapActor 内 2Hz 行军推进、抵达行为与战毕结算逻辑
	slgWorldMarchManager  *manager.SlgWorldMarchManager  `inject:""` //执行 PlayerActor 内 14 种出征行军、改道加速召回与侦查逻辑
	slgWorldActionManager *manager.SlgWorldActionManager `inject:""` //执行 PlayerActor 内视口订阅、搜索、迁城护盾、书签奇观与集结交互逻辑

	stopCh chan struct{} //通知 2Hz 行军与 3s 宏观沙盘后台协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgWorldService *SlgWorldService) Name() string { return "SlgWorldService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序（晚于 Player/Rally，早于 SlgBattle）
*/
func (slgWorldService *SlgWorldService) Order() int { return di.OrderSlgWorld }

/*
功能: Init 初始化运行期信号通道
*/
func (slgWorldService *SlgWorldService) Init() error {
	slgWorldService.stopCh = make(chan struct{})
	return nil
}

/*
功能: actorID 构造当前游戏服唯一权威大地图 SlgMapActorID
*/
func (slgWorldService *SlgWorldService) actorID() mapactor.SlgMapActorID {
	return mapactor.SlgMapActorID{ServerID: slgWorldService.appConfig.Node.EffectiveServerID()}
}

/*
功能: Start 初始化唯一 600×600 SlgMapActor 并启动 2Hz 行军推进、30s 脏盘刷库与 3s 宏观沙盘刷新定时器
*/
func (slgWorldService *SlgWorldService) Start() error {
	// 1. 同步初始化唯一 SlgMapActor（在 Actor 邮箱内启动异步写回缓冲区、恢复本服持久实体与部队并补刷 36 生态区）
	if _, err := actor.CallProto[*rpcpb.SlgMapInitAnswer](
		slgWorldService.actorID(),
		&rpcpb.SlgMapInitAsk{},
	); err != nil {
		slog.Warn("init SlgMapActor failed", "serverId", slgWorldService.appConfig.Node.EffectiveServerID(), "error", err)
	}
	slog.Info("initialized unified SLG SlgMapActor with 30x30 in-memory AOI grid",
		"serverId", slgWorldService.appConfig.Node.EffectiveServerID(),
		"mode", slgWorldService.appConfig.Node.ServerMode,
	)

	// 2. 启动 2Hz 行军驱动（每 60 拍 = 30s 触发时间片补刷与脏盘落库）与 3s 宏观沙盘刷新协程
	go func() {
		marchTicker := time.NewTicker(500 * time.Millisecond)
		macroTicker := time.NewTicker(3 * time.Second)
		defer marchTicker.Stop()
		defer macroTicker.Stop()
		tickCount := 0
		for {
			select {
			case <-slgWorldService.stopCh:
				return
			case <-marchTicker.C:
				tickCount++
				flushDb := tickCount%60 == 0
				_ = actor.PostProto(slgWorldService.actorID(), &rpcpb.SlgMapTickAsk{
					NowMs:   clock.NowMillis(),
					FlushDb: flushDb,
				})
			case <-macroTicker.C:
				_ = actor.PostProto(slgWorldService.actorID(), &rpcpb.SlgMapMacroTickAsk{
					NowMs: clock.NowMillis(),
				})
			}
		}
	}()
	return nil
}

/*
功能: Stop 停止后台定时驱动并全量刷盘后优雅关闭 SlgMapActor
*/
func (slgWorldService *SlgWorldService) Stop() error {
	if slgWorldService.stopCh != nil {
		select {
		case <-slgWorldService.stopCh:
		default:
			close(slgWorldService.stopCh)
		}
	}
	return actor.FinalizeProto[mapactor.SlgMapActorID](&rpcpb.SlgMapShutdownAsk{})
}

////////// 实现 playermgr.WorldCityHooks 与跨服主城协调接口 //////////

/*
功能: CallSlgMapActorEnsureCity 同步调用 SlgMapActor 确保玩家在当前大地图拥有主城坐标并完成建城落位
*/
func (slgWorldService *SlgWorldService) CallSlgMapActorEnsureCity(
	playerID int64, nickname string, allianceID int64, allianceTag string,
	homeSectorID int32, castleLevel int32, power int64, existingCityObjID int64,
) (int64, int32, int32, bool) {
	// 1. 同步调用 SlgMapActor 执行幂等建城或已有主城校验
	slgMapEnsureCityAnswer, err := actor.CallProto[*rpcpb.SlgMapEnsureCityAnswer](slgWorldService.actorID(), &rpcpb.SlgMapEnsureCityAsk{
		PlayerId:     playerID,
		Nickname:     nickname,
		AllianceId:   allianceID,
		AllianceTag:  allianceTag,
		HomeSectorId: homeSectorID,
		CastleLevel:  castleLevel,
		Power:        power,
		ExistingObj:  existingCityObjID,
	})
	// 2. 校验结果并返回最终权威主城实体 ID 与坐标
	if err != nil || slgMapEnsureCityAnswer == nil || !slgMapEnsureCityAnswer.GetOk() {
		return 0, 0, 0, false
	}
	return slgMapEnsureCityAnswer.GetCityObjId(), slgMapEnsureCityAnswer.GetX(), slgMapEnsureCityAnswer.GetY(), true
}

/*
功能: PostSlgMapActorSyncCityMeta 异步向 SlgMapActor 投递主城等级、战力、联盟标签、护盾与城墙状态同步
*/
func (slgWorldService *SlgWorldService) PostSlgMapActorSyncCityMeta(
	playerID int64, nickname string, allianceID int64, allianceTag string,
	castleLevel int32, power int64, shieldEndMs int64, wallHP int32, maxWallHP int32, burnEndMs int64,
) {
	// 1. 组装主城外观、联盟标签、护盾与城墙状态同步消息并异步投递至 SlgMapActor
	_ = actor.PostProto(slgWorldService.actorID(), &rpcpb.SlgMapSyncCityMetaAsk{
		PlayerId:    playerID,
		Nickname:    nickname,
		AllianceId:  allianceID,
		AllianceTag: allianceTag,
		CastleLevel: castleLevel,
		Power:       power,
		ShieldEndMs: shieldEndMs,
		WallHp:      wallHP,
		MaxWallHp:   maxWallHP,
		BurnEndMs:   burnEndMs,
	})
}

/*
功能: CallSlgMapActorRemoveCity 同步调用 SlgMapActor 在迁服迁出时摘除玩家主城对象与索引
*/
func (slgWorldService *SlgWorldService) CallSlgMapActorRemoveCity(playerID int64, cityObjID int64, checkMarch bool) (bool, clientpb.ErrorCode) {
	slgMapRemoveCityAnswer, err := actor.CallProto[*rpcpb.SlgMapRemoveCityAnswer](slgWorldService.actorID(), &rpcpb.SlgMapRemoveCityAsk{
		PlayerId:   playerID,
		CityObjId:  cityObjID,
		CheckMarch: checkMarch,
	})
	if err != nil || slgMapRemoveCityAnswer == nil {
		return false, clientpb.ErrorCode_ERROR_CODE_UNKNOWN
	}
	return slgMapRemoveCityAnswer.GetOk(), clientpb.ErrorCode(slgMapRemoveCityAnswer.GetErrorCode())
}

/*
功能: CallSlgMapActorSetCityShadow 同步调用 SlgMapActor 在原服主城设置或解除跨服虚影保护标记
*/
func (slgWorldService *SlgWorldService) CallSlgMapActorSetCityShadow(playerID int64, shadow bool) bool {
	slgMapSetShadowAnswer, err := actor.CallProto[*rpcpb.SlgMapSetShadowAnswer](slgWorldService.actorID(), &rpcpb.SlgMapSetShadowAsk{
		PlayerId:    playerID,
		CrossShadow: shadow,
	})
	return err == nil && slgMapSetShadowAnswer != nil && slgMapSetShadowAnswer.GetOk()
}

/*
功能: CallSlgMapActorCountPlayerTroops 同步调用 SlgMapActor 统计指定玩家当前在外部队总数
*/
func (slgWorldService *SlgWorldService) CallSlgMapActorCountPlayerTroops(playerID int64) int32 {
	slgMapCountPlayerTroopsAnswer, err := actor.CallProto[*rpcpb.SlgMapCountPlayerTroopsAnswer](
		slgWorldService.actorID(),
		&rpcpb.SlgMapCountPlayerTroopsAsk{PlayerId: playerID},
	)
	if err != nil || slgMapCountPlayerTroopsAnswer == nil || !slgMapCountPlayerTroopsAnswer.GetOk() {
		return 0
	}
	return slgMapCountPlayerTroopsAnswer.GetCount()
}

/*
功能: CallSlgMapActorRecallAllPlayerTroops 同步调用 SlgMapActor 强制召回指定玩家全图所有在外部队并瞬时归城
*/
func (slgWorldService *SlgWorldService) CallSlgMapActorRecallAllPlayerTroops(playerID int64) {
	_, _ = actor.CallProto[*rpcpb.SlgMapRecallAllOfPlayerAnswer](
		slgWorldService.actorID(),
		&rpcpb.SlgMapRecallAllOfPlayerAsk{PlayerId: playerID},
	)
}

/*
功能: CallSlgMapActorPlaceFlag 同步调用 SlgMapActor 在大地图放置联盟领地旗帜或联盟要塞
*/
func (slgWorldService *SlgWorldService) CallSlgMapActorPlaceFlag(
	playerID int64, nickname string, allianceID int64, allianceTag string, homeSectorID int32, objType clientpb.SlgMapObjType, x, y int32,
) (int64, clientpb.ErrorCode) {
	// 1. 同步调用 SlgMapActor 在指定坐标校验占地并放置联盟旗帜或要塞
	slgMapPlaceFlagAnswer, err := actor.CallProto[*rpcpb.SlgMapPlaceFlagAnswer](
		slgWorldService.actorID(),
		&rpcpb.SlgMapPlaceFlagAsk{
			PlayerId:     playerID,
			ObjType:      int32(objType),
			X:            x,
			Y:            y,
			Nickname:     nickname,
			AllianceId:   allianceID,
			AllianceTag:  allianceTag,
			HomeSectorId: homeSectorID,
		},
	)
	// 2. 解析落位结果并返回新建实体 ID 或业务错误码
	if err != nil || slgMapPlaceFlagAnswer == nil {
		return 0, clientpb.ErrorCode_ERROR_CODE_UNKNOWN
	}
	if !slgMapPlaceFlagAnswer.GetOk() {
		return 0, clientpb.ErrorCode(slgMapPlaceFlagAnswer.GetErrorCode())
	}
	return slgMapPlaceFlagAnswer.GetObjId(), clientpb.ErrorCode_ERROR_CODE_OK
}

////////// 实现 battlemgr.BattleMapCallback 与 rallymgr.RallyLaunchCallback 接口 //////////

/*
功能: PostSlgMapActorBroadcastBattleFrame 实现 BattleMapCallback，将实时战斗帧异步投递至 SlgMapActor 做九宫格广播
*/
func (slgWorldService *SlgWorldService) PostSlgMapActorBroadcastBattleFrame(battleFramePush *clientpb.SlgBattleFramePush) {
	frameBytes, err := proto.Marshal(battleFramePush)
	if err != nil {
		return
	}
	_ = actor.PostProto(
		slgWorldService.actorID(),
		&rpcpb.SlgMapBroadcastBattleAsk{FrameRaw: frameBytes},
	)
}

/*
功能: PostSlgMapActorBattleFinished 实现 BattleMapCallback，将战毕结果异步回写给 SlgMapActor 结算伤亡、打飞与返城
*/
func (slgWorldService *SlgWorldService) PostSlgMapActorBattleFinished(battleFinishResult battlemgr.BattleFinishResult) {
	resultBytes, _ := json.Marshal(battleFinishResult)
	_ = actor.PostProto(
		slgWorldService.actorID(),
		&rpcpb.SlgMapBattleFinishedAsk{ResultJson: resultBytes},
	)
}

/*
功能: PostSlgMapActorLaunchRallyArmy 实现 RallyLaunchCallback，将集结大军异步投递至 SlgMapActor 落位出征
*/
func (slgWorldService *SlgWorldService) PostSlgMapActorLaunchRallyArmy(rallyLaunchPayload rallymgr.RallyLaunchPayload) {
	// 1. 优先复用队长预分配部队 ID（便于战毕归城准确释放队长统帅槽位），缺失时兜底分配新雪花 ID
	troopID := rallyLaunchPayload.LeaderTroopID
	if troopID <= 0 {
		var err error
		troopID, err = slgWorldService.idService.NextTroopID()
		if err != nil {
			return
		}
	}
	troopDoc := manager.BuildTroopForRallyLaunch(rallyLaunchPayload, troopID)
	// 2. 序列化部队快照并异步投递至 SlgMapActor 落位出征
	troopBytes, _ := json.Marshal(troopDoc)
	_ = actor.PostProto(
		slgWorldService.actorID(),
		&rpcpb.SlgMapSpawnTroopAsk{
			PlayerId:  rallyLaunchPayload.LeaderPlayerID,
			TroopJson: troopBytes,
		},
	)
}

/*
功能: PostSlgMapActorRecallTroop 实现 RallyLaunchCallback，集结解散/踢人/发车迟到时异步通知 SlgMapActor 召回驰援部队返城
*/
func (slgWorldService *SlgWorldService) PostSlgMapActorRecallTroop(playerID int64, troopID int64) {
	if playerID <= 0 || troopID <= 0 {
		return
	}
	_ = actor.PostProto(
		slgWorldService.actorID(),
		&rpcpb.SlgMapRecallTroopAsk{
			PlayerId:  playerID,
			TroopId:   troopID,
			FromRally: true,
		},
	)
}

/*
功能: PostSlgMapActorConsumeRallyTroop 实现 RallyLaunchCallback，驰援部队抵达确认后异步通知 SlgMapActor 摘除已入城合流的部队实体
*/
func (slgWorldService *SlgWorldService) PostSlgMapActorConsumeRallyTroop(troopID int64) {
	if troopID <= 0 {
		return
	}
	_ = actor.PostProto(
		slgWorldService.actorID(),
		&rpcpb.SlgMapConsumeRallyTroopAsk{TroopId: troopID},
	)
}

////////// 供客户端业务 Handler 调用的大地图交互薄入口（PlayerActor 邮箱内执行） //////////

/*
功能: HandleViewportSubscribe 更新玩家大地图视口范围订阅并返回可见 AOI 桶快照
*/
func (slgWorldService *SlgWorldService) HandleViewportSubscribe(playerActor *playeractor.PlayerActor, slgViewportSubscribeReq *clientpb.SlgViewportSubscribeReq) {
	slgWorldService.slgWorldActionManager.HandleViewportSubscribe(playerActor, slgViewportSubscribeReq)
}

/*
功能: HandleObjDetail 查询单个大地图实体的实时详情信息
*/
func (slgWorldService *SlgWorldService) HandleObjDetail(playerActor *playeractor.PlayerActor, slgObjDetailReq *clientpb.SlgObjDetailReq) {
	slgWorldService.slgWorldActionManager.HandleObjDetail(playerActor, slgObjDetailReq)
}

/*
功能: HandleMapSearch 按实体类型与等级搜索全图距离玩家最近的野外目标
*/
func (slgWorldService *SlgWorldService) HandleMapSearch(playerActor *playeractor.PlayerActor, slgMapSearchReq *clientpb.SlgMapSearchReq) {
	slgWorldService.slgWorldActionManager.HandleMapSearch(playerActor, slgMapSearchReq)
}

/*
功能: HandleMarchCreate 14 种行军出征统一入口（在 PlayerActor 邮箱内校验并预扣兵力/英雄/体力）
*/
func (slgWorldService *SlgWorldService) HandleMarchCreate(playerActor *playeractor.PlayerActor, slgMarchCreateReq *clientpb.SlgMarchCreateReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchCreate(playerActor, slgMarchCreateReq)
}

/*
功能: HandleMarchRedirect 自由行军中途改道或战中换目标走位
*/
func (slgWorldService *SlgWorldService) HandleMarchRedirect(playerActor *playeractor.PlayerActor, slgMarchRedirectReq *clientpb.SlgMarchRedirectReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchRedirect(playerActor, slgMarchRedirectReq)
}

/*
功能: HandleMarchSpeedup 消耗加速卡缩短在外部队剩余行军耗时
*/
func (slgWorldService *SlgWorldService) HandleMarchSpeedup(playerActor *playeractor.PlayerActor, slgMarchSpeedupReq *clientpb.SlgMarchSpeedupReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchSpeedup(playerActor, slgMarchSpeedupReq)
}

/*
功能: HandleMarchRecall 中途召回单支在外部队返回主城
*/
func (slgWorldService *SlgWorldService) HandleMarchRecall(playerActor *playeractor.PlayerActor, slgMarchRecallReq *clientpb.SlgMarchRecallReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchRecall(playerActor, slgMarchRecallReq)
}

/*
功能: HandleScout 派遣高速斥候侦查目标城池或据点
*/
func (slgWorldService *SlgWorldService) HandleScout(playerActor *playeractor.PlayerActor, slgScoutReq *clientpb.SlgScoutReq) {
	slgWorldService.slgWorldMarchManager.HandleScout(playerActor, slgScoutReq)
}

/*
功能: HandleCityRelocate 处理玩家定点迁城或随机迁城请求
*/
func (slgWorldService *SlgWorldService) HandleCityRelocate(playerActor *playeractor.PlayerActor, slgCityRelocateReq *clientpb.SlgCityRelocateReq) {
	slgWorldService.slgWorldActionManager.HandleCityRelocate(playerActor, slgCityRelocateReq)
}

/*
功能: HandlePeaceShield 消耗护盾道具开启主城和平免战保护罩
*/
func (slgWorldService *SlgWorldService) HandlePeaceShield(playerActor *playeractor.PlayerActor, slgPeaceShieldReq *clientpb.SlgPeaceShieldReq) {
	slgWorldService.slgWorldActionManager.HandlePeaceShield(playerActor, slgPeaceShieldReq)
}

/*
功能: HandleBookmarkOp 增删查玩家个人大地图坐标书签收藏
*/
func (slgWorldService *SlgWorldService) HandleBookmarkOp(playerActor *playeractor.PlayerActor, slgBookmarkOpReq *clientpb.SlgBookmarkOpReq) {
	slgWorldService.slgWorldActionManager.HandleBookmarkOp(playerActor, slgBookmarkOpReq)
}

/*
功能: HandleWonderInfo 查询全服王座、关隘与圣坛实时占领归属信息
*/
func (slgWorldService *SlgWorldService) HandleWonderInfo(playerActor *playeractor.PlayerActor) {
	slgWorldService.slgWorldActionManager.HandleWonderInfo(playerActor)
}

/*
功能: HandleRallyList 查询玩家所属联盟当前活跃的集结房间列表
*/
func (slgWorldService *SlgWorldService) HandleRallyList(playerActor *playeractor.PlayerActor) {
	slgWorldService.slgWorldActionManager.HandleRallyList(playerActor)
}

/*
功能: HandleRallyCreate 创建联盟集结房间
*/
func (slgWorldService *SlgWorldService) HandleRallyCreate(playerActor *playeractor.PlayerActor, slgRallyCreateReq *clientpb.SlgRallyCreateReq) {
	slgWorldService.slgWorldActionManager.HandleRallyCreate(playerActor, slgRallyCreateReq)
}

/*
功能: HandleRallyJoin 派遣援军加入同盟集结房间
*/
func (slgWorldService *SlgWorldService) HandleRallyJoin(playerActor *playeractor.PlayerActor, slgRallyJoinReq *clientpb.SlgRallyJoinReq) {
	slgWorldService.slgWorldActionManager.HandleRallyJoin(playerActor, slgRallyJoinReq)
}

/*
功能: HandleRallyKickOrCancel 集结队长解散集结或踢出指定参与者
*/
func (slgWorldService *SlgWorldService) HandleRallyKickOrCancel(playerActor *playeractor.PlayerActor, slgRallyKickOrCancelReq *clientpb.SlgRallyKickOrCancelReq) {
	slgWorldService.slgWorldActionManager.HandleRallyKickOrCancel(playerActor, slgRallyKickOrCancelReq)
}

/*
功能: HandleMonsterSiegeStart 触发怪物攻城 PvE 防守演练
*/
func (slgWorldService *SlgWorldService) HandleMonsterSiegeStart(playerActor *playeractor.PlayerActor, slgMonsterSiegeStartReq *clientpb.SlgMonsterSiegeStartReq) {
	slgWorldService.slgWorldMarchManager.HandleMonsterSiegeStart(playerActor, slgMonsterSiegeStartReq)
}

////////// SlgMapActor 邮箱回调薄入口（供 SlgMapActorHandler 绑定） //////////

/*
功能: HandleInitMap Actor 邮箱回调：初始化唯一大地图并恢复持久实体与野外配额
*/
func (slgWorldService *SlgWorldService) HandleInitMap(slgMapActor *mapactor.SlgMapActor, slgMapInitAsk *rpcpb.SlgMapInitAsk) (*rpcpb.SlgMapInitAnswer, error) {
	return slgWorldService.slgMapManager.HandleInitMap(slgMapActor, slgMapInitAsk)
}

/*
功能: HandleEnsureMapCity Actor 邮箱回调：幂等落位玩家主城
*/
func (slgWorldService *SlgWorldService) HandleEnsureMapCity(slgMapActor *mapactor.SlgMapActor, slgMapEnsureCityAsk *rpcpb.SlgMapEnsureCityAsk) (*rpcpb.SlgMapEnsureCityAnswer, error) {
	return slgWorldService.slgMapManager.HandleEnsureMapCity(slgMapActor, slgMapEnsureCityAsk)
}

/*
功能: HandleRemoveMapCity Actor 邮箱回调：迁服摘除玩家主城
*/
func (slgWorldService *SlgWorldService) HandleRemoveMapCity(slgMapActor *mapactor.SlgMapActor, slgMapRemoveCityAsk *rpcpb.SlgMapRemoveCityAsk) (*rpcpb.SlgMapRemoveCityAnswer, error) {
	return slgWorldService.slgMapManager.HandleRemoveMapCity(slgMapActor, slgMapRemoveCityAsk)
}

/*
功能: HandleSetMapCityShadow Actor 邮箱回调：设置或解除主城跨服虚影保护
*/
func (slgWorldService *SlgWorldService) HandleSetMapCityShadow(slgMapActor *mapactor.SlgMapActor, slgMapSetShadowAsk *rpcpb.SlgMapSetShadowAsk) (*rpcpb.SlgMapSetShadowAnswer, error) {
	return slgWorldService.slgMapManager.HandleSetMapCityShadow(slgMapActor, slgMapSetShadowAsk)
}

/*
功能: HandleRelocateMapCity Actor 邮箱回调：随机/定点/新手迁城
*/
func (slgWorldService *SlgWorldService) HandleRelocateMapCity(slgMapActor *mapactor.SlgMapActor, slgMapRelocateCityAsk *rpcpb.SlgMapRelocateCityAsk) (*rpcpb.SlgMapRelocateCityAnswer, error) {
	return slgWorldService.slgMapManager.HandleRelocateMapCity(slgMapActor, slgMapRelocateCityAsk)
}

/*
功能: HandleSyncMapCityMeta Actor 邮箱回调：同步主城外观元数据
*/
func (slgWorldService *SlgWorldService) HandleSyncMapCityMeta(slgMapActor *mapactor.SlgMapActor, slgMapSyncCityMetaAsk *rpcpb.SlgMapSyncCityMetaAsk) (*rpcpb.SlgMapSyncCityMetaAnswer, error) {
	return slgWorldService.slgMapManager.HandleSyncMapCityMeta(slgMapActor, slgMapSyncCityMetaAsk)
}

/*
功能: HandleSubscribeMapViewport Actor 邮箱回调：更新视口 AOI 订阅并推送快照
*/
func (slgWorldService *SlgWorldService) HandleSubscribeMapViewport(slgMapActor *mapactor.SlgMapActor, slgMapViewportSubscribeAsk *rpcpb.SlgMapViewportSubscribeAsk) (*rpcpb.SlgMapViewportSubscribeAnswer, error) {
	return slgWorldService.slgMapManager.HandleSubscribeMapViewport(slgMapActor, slgMapViewportSubscribeAsk)
}

/*
功能: HandleQueryMapObjDetail Actor 邮箱回调：查询单个静态实体详情
*/
func (slgWorldService *SlgWorldService) HandleQueryMapObjDetail(slgMapActor *mapactor.SlgMapActor, slgMapObjDetailAsk *rpcpb.SlgMapObjDetailAsk) (*rpcpb.SlgMapObjDetailAnswer, error) {
	return slgWorldService.slgMapManager.HandleQueryMapObjDetail(slgMapActor, slgMapObjDetailAsk)
}

/*
功能: HandleSearchNearestMapObj Actor 邮箱回调：搜索全图最近野外目标
*/
func (slgWorldService *SlgWorldService) HandleSearchNearestMapObj(slgMapActor *mapactor.SlgMapActor, slgMapSearchNearestAsk *rpcpb.SlgMapSearchNearestAsk) (*rpcpb.SlgMapSearchNearestAnswer, error) {
	return slgWorldService.slgMapManager.HandleSearchNearestMapObj(slgMapActor, slgMapSearchNearestAsk)
}

/*
功能: HandleSpawnMapTroop Actor 邮箱回调：大地图落位新出征部队
*/
func (slgWorldService *SlgWorldService) HandleSpawnMapTroop(slgMapActor *mapactor.SlgMapActor, slgMapSpawnTroopAsk *rpcpb.SlgMapSpawnTroopAsk) (*rpcpb.SlgMapSpawnTroopAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleSpawnMapTroop(slgMapActor, slgMapSpawnTroopAsk)
}

/*
功能: HandleRedirectMapTroop Actor 邮箱回调：自由行军改道或战中换目标
*/
func (slgWorldService *SlgWorldService) HandleRedirectMapTroop(slgMapActor *mapactor.SlgMapActor, slgMapRedirectTroopAsk *rpcpb.SlgMapRedirectTroopAsk) (*rpcpb.SlgMapRedirectTroopAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleRedirectMapTroop(slgMapActor, slgMapRedirectTroopAsk)
}

/*
功能: HandleSpeedupMapTroop Actor 邮箱回调：部队行军加速
*/
func (slgWorldService *SlgWorldService) HandleSpeedupMapTroop(slgMapActor *mapactor.SlgMapActor, slgMapSpeedupTroopAsk *rpcpb.SlgMapSpeedupTroopAsk) (*rpcpb.SlgMapSpeedupTroopAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleSpeedupMapTroop(slgMapActor, slgMapSpeedupTroopAsk)
}

/*
功能: HandleRecallMapTroop Actor 邮箱回调：单支部队撤军返城
*/
func (slgWorldService *SlgWorldService) HandleRecallMapTroop(slgMapActor *mapactor.SlgMapActor, slgMapRecallTroopAsk *rpcpb.SlgMapRecallTroopAsk) (*rpcpb.SlgMapRecallTroopAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleRecallMapTroop(slgMapActor, slgMapRecallTroopAsk)
}

/*
功能: HandleConsumeMapRallyTroop Actor 邮箱回调：摘除已确认汇合入城的集结驰援部队实体
*/
func (slgWorldService *SlgWorldService) HandleConsumeMapRallyTroop(slgMapActor *mapactor.SlgMapActor, slgMapConsumeRallyTroopAsk *rpcpb.SlgMapConsumeRallyTroopAsk) (*rpcpb.SlgMapConsumeRallyTroopAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleConsumeMapRallyTroop(slgMapActor, slgMapConsumeRallyTroopAsk)
}

/*
功能: HandleCountMapPlayerTroops Actor 邮箱回调：统计玩家全图在外部队数
*/
func (slgWorldService *SlgWorldService) HandleCountMapPlayerTroops(slgMapActor *mapactor.SlgMapActor, slgMapCountPlayerTroopsAsk *rpcpb.SlgMapCountPlayerTroopsAsk) (*rpcpb.SlgMapCountPlayerTroopsAnswer, error) {
	return slgWorldService.slgMapManager.HandleCountMapPlayerTroops(slgMapActor, slgMapCountPlayerTroopsAsk)
}

/*
功能: HandleRecallAllMapPlayerTroops Actor 邮箱回调：强制瞬归玩家全部部队
*/
func (slgWorldService *SlgWorldService) HandleRecallAllMapPlayerTroops(slgMapActor *mapactor.SlgMapActor, slgMapRecallAllOfPlayerAsk *rpcpb.SlgMapRecallAllOfPlayerAsk) (*rpcpb.SlgMapRecallAllOfPlayerAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleRecallAllMapPlayerTroops(slgMapActor, slgMapRecallAllOfPlayerAsk)
}

/*
功能: HandleQueryMapWonderInfo Actor 邮箱回调：查询全服王座与战略据点信息
*/
func (slgWorldService *SlgWorldService) HandleQueryMapWonderInfo(slgMapActor *mapactor.SlgMapActor, slgMapWonderInfoAsk *rpcpb.SlgMapWonderInfoAsk) (*rpcpb.SlgMapWonderInfoAnswer, error) {
	return slgWorldService.slgMapManager.HandleQueryMapWonderInfo(slgMapActor, slgMapWonderInfoAsk)
}

/*
功能: HandlePlaceMapAllianceFlag Actor 邮箱回调：大地图放置联盟领地旗帜或要塞
*/
func (slgWorldService *SlgWorldService) HandlePlaceMapAllianceFlag(slgMapActor *mapactor.SlgMapActor, slgMapPlaceFlagAsk *rpcpb.SlgMapPlaceFlagAsk) (*rpcpb.SlgMapPlaceFlagAnswer, error) {
	return slgWorldService.slgMapManager.HandlePlaceMapAllianceFlag(slgMapActor, slgMapPlaceFlagAsk)
}

/*
功能: HandleBroadcastMapBattleFrame Actor 邮箱回调：九宫格广播实时战斗帧
*/
func (slgWorldService *SlgWorldService) HandleBroadcastMapBattleFrame(slgMapActor *mapactor.SlgMapActor, slgMapBroadcastBattleAsk *rpcpb.SlgMapBroadcastBattleAsk) (*rpcpb.SlgMapBroadcastBattleAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleBroadcastMapBattleFrame(slgMapActor, slgMapBroadcastBattleAsk)
}

/*
功能: HandleSettleMapBattleResult Actor 邮箱回调：战毕结算与城防归零强制打飞
*/
func (slgWorldService *SlgWorldService) HandleSettleMapBattleResult(slgMapActor *mapactor.SlgMapActor, slgMapBattleFinishedAsk *rpcpb.SlgMapBattleFinishedAsk) (*rpcpb.SlgMapBattleFinishedAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleSettleMapBattleResult(slgMapActor, slgMapBattleFinishedAsk)
}

/*
功能: HandleTickMapTroops Actor 邮箱回调：2Hz 全图行军推进、时间片生态补刷与 30s 脏盘刷库
*/
func (slgWorldService *SlgWorldService) HandleTickMapTroops(slgMapActor *mapactor.SlgMapActor, slgMapTickAsk *rpcpb.SlgMapTickAsk) (*rpcpb.SlgMapTickAnswer, error) {
	return slgWorldService.slgMapMarchManager.HandleTickMapTroops(slgMapActor, slgMapTickAsk)
}

/*
功能: HandleTickMapMacro Actor 邮箱回调：3s 宏观沙盘快照刷新
*/
func (slgWorldService *SlgWorldService) HandleTickMapMacro(slgMapActor *mapactor.SlgMapActor, slgMapMacroTickAsk *rpcpb.SlgMapMacroTickAsk) (*rpcpb.SlgMapMacroTickAnswer, error) {
	return slgWorldService.slgMapManager.HandleTickMapMacro(slgMapActor, slgMapMacroTickAsk)
}

/*
功能: HandleShutdownMap Actor 邮箱回调：停服全量刷盘并关闭 SlgMapActor
*/
func (slgWorldService *SlgWorldService) HandleShutdownMap(slgMapActor *mapactor.SlgMapActor, _ *rpcpb.SlgMapShutdownAsk) (*rpcpb.SlgMapShutdownAnswer, error) {
	return slgWorldService.slgMapManager.HandleShutdownMap(slgMapActor)
}
