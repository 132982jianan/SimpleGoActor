package slgworld

import (
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	worldactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/manager"
)

/*
大地图全局协调与客户端地图请求对外唯一服务入口，同时实现 playermgr.WorldCityHooks 接口（由 common/di 自动注入 PlayerManager，零循环依赖）
*/
type SlgWorldService struct {
	appConfig             *config.AppConfig              `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager          *actor.ActorManager            `inject:""` //用于按 ActorID 调度、投递或注册 SlgWorldCoordActor 消息
	slgWorldManager       *manager.SlgWorldManager       `inject:""` //在 SlgWorldCoordActor 内维护全服主城索引与跨区调度逻辑
	slgWorldMarchManager  *manager.SlgWorldMarchManager  `inject:""` //处理 14 种出征行军、改道加速召回、斥候侦查与野怪攻城逻辑
	slgWorldActionManager *manager.SlgWorldActionManager `inject:""` //处理视口订阅、实体搜索、迁城护盾、书签奇观与集结交互逻辑

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgWorldService *SlgWorldService) Name() string { return "SlgWorldService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (slgWorldService *SlgWorldService) Order() int { return di.OrderSlgWorld }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgWorldService *SlgWorldService) Init() error {
	slgWorldService.stopCh = make(chan struct{})
	return nil
}

/*
功能: actorID 构造当前服务在单服内对应的单例 ActorID 路由键
*/
func (slgWorldService *SlgWorldService) actorID() worldactor.SlgWorldCoordActorID {
	return worldactor.SlgWorldCoordActorID{ServerID: slgWorldService.appConfig.Node.EffectiveServerID()}
}

/*
功能: Start 启动当前服务的后台宏观巡检定时任务
*/
func (slgWorldService *SlgWorldService) Start() error {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-slgWorldService.stopCh:
				return
			case <-ticker.C:
				_ = slgWorldService.actorManager.PostProto(slgWorldService.actorID(), &rpcpb.SlgWorldMacroTickAsk{
					NowMs: clock.NowMillis(),
				})
			}
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止当前服务并关闭 SlgWorldCoordActor
*/
func (slgWorldService *SlgWorldService) Stop() error {
	if slgWorldService.stopCh != nil {
		select {
		case <-slgWorldService.stopCh:
		default:
			close(slgWorldService.stopCh)
		}
	}
	return actor.FinalizeProtoWith[worldactor.SlgWorldCoordActorID](slgWorldService.actorManager, &rpcpb.SlgWorldShutdownAsk{})
}

////////// 实现 playermgr.WorldCityHooks 与跨服主城协调接口 //////////

/*
功能: EnsurePlayerCity 确保玩家在当前大地图拥有主城坐标并完成建城落位
*/
func (slgWorldService *SlgWorldService) EnsurePlayerCity(
	playerID int64, nickname string, allianceID int64, allianceTag string,
	homeSectorID int32, castleLevel int32, power int64, existingCityObjID int64,
) (int64, int32, int32, bool) {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldEnsureCityAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldEnsureCityAsk{
		PlayerId:     playerID,
		Nickname:     nickname,
		AllianceId:   allianceID,
		AllianceTag:  allianceTag,
		HomeSectorId: homeSectorID,
		CastleLevel:  castleLevel,
		Power:        power,
		ExistingObj:  existingCityObjID,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return 0, 0, 0, false
	}
	return ans.GetCityObjId(), ans.GetX(), ans.GetY(), true
}

/*
功能: SyncPlayerCityMeta 将玩家主城等级、战力、联盟标签与护盾状态同步刷新至大地图
*/
func (slgWorldService *SlgWorldService) SyncPlayerCityMeta(
	playerID int64, nickname string, allianceID int64, allianceTag string,
	castleLevel int32, power int64, shieldEndMs int64, wallHP int32, maxWallHP int32, burnEndMs int64,
) {
	_ = slgWorldService.actorManager.PostProto(slgWorldService.actorID(), &rpcpb.SlgWorldSyncCityMetaAsk{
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
功能: RemoveCityForTransfer 迁服迁出时从原服大地图彻底摘除玩家主城对象与索引
*/
func (slgWorldService *SlgWorldService) RemoveCityForTransfer(playerID int64, cityObjID int64, checkMarch bool) (bool, clientpb.ErrorCode) {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldRemoveCityAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldRemoveCityAsk{
		PlayerId:   playerID,
		CityObjId:  cityObjID,
		CheckMarch: checkMarch,
	})
	if err != nil || ans == nil {
		return false, clientpb.ErrorCode_ERROR_CODE_UNKNOWN
	}
	return ans.GetOk(), clientpb.ErrorCode(ans.GetErrorCode())
}

/*
功能: SetCityCrossShadow 玩家进出 KvK 时在原服主城设置或解除跨服虚影保护标记
*/
func (slgWorldService *SlgWorldService) SetCityCrossShadow(playerID int64, shadow bool) bool {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldSetShadowAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldSetShadowAsk{
		PlayerId:    playerID,
		CrossShadow: shadow,
	})
	return err == nil && ans != nil && ans.GetOk()
}

/*
功能: CountActiveTroops 统计指定玩家当前在大地图行军或驻守的在外部队总数
*/
func (slgWorldService *SlgWorldService) CountActiveTroops(playerID int64) int32 {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldCountTroopsAnswer](
		slgWorldService.actorManager,
		slgWorldService.actorID(),
		&rpcpb.SlgWorldCountTroopsAsk{PlayerId: playerID},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return 0
	}
	return ans.GetCount()
}

/*
功能: ForceRecallAllTroops 强制召回指定玩家在全部 36 块大地图中的所有在外部队
*/
func (slgWorldService *SlgWorldService) ForceRecallAllTroops(playerID int64) {
	_, _ = actor.CallProtoWith[*rpcpb.SlgWorldRecallAllTroopsAnswer](
		slgWorldService.actorManager,
		slgWorldService.actorID(),
		&rpcpb.SlgWorldRecallAllTroopsAsk{PlayerId: playerID},
	)
}

/*
功能: PlaceAllianceFlag 在指定大地图坐标放置联盟领地旗帜或要塞并同步至对应 Region
*/
func (slgWorldService *SlgWorldService) PlaceAllianceFlag(playerID int64, nickname string, allianceID int64, allianceTag string, homeSectorID int32, objType clientpb.SlgMapObjType, x, y int32) (int64, clientpb.ErrorCode) {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldPlaceFlagAnswer](
		slgWorldService.actorManager,
		slgWorldService.actorID(),
		&rpcpb.SlgWorldPlaceFlagAsk{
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
	if err != nil || ans == nil || !ans.GetOk() {
		code := clientpb.ErrorCode_SLG_RELOCATE_BLOCKED
		if ans != nil && ans.GetErrorCode() > 0 {
			code = clientpb.ErrorCode(ans.GetErrorCode())
		}
		return 0, code
	}
	return ans.GetObjId(), clientpb.ErrorCode_ERROR_CODE_OK
}

////////// 客户端地图与集结协议委派入口 //////////

/*
功能: HandleViewportSubscribe 更新玩家大地图视口范围订阅
*/
func (slgWorldService *SlgWorldService) HandleViewportSubscribe(playerActor *playeractor.PlayerActor, req *clientpb.SlgViewportSubscribeReq) {
	slgWorldService.slgWorldActionManager.HandleViewportSubscribe(playerActor, req)
}

/*
功能: HandleObjDetail 查询大地图单个静态实体的详细信息
*/
func (slgWorldService *SlgWorldService) HandleObjDetail(playerActor *playeractor.PlayerActor, req *clientpb.SlgObjDetailReq) {
	slgWorldService.slgWorldActionManager.HandleObjDetail(playerActor, req)
}

/*
功能: HandleMapSearch 按实体类型与等级在大地图范围内搜索最近目标坐标
*/
func (slgWorldService *SlgWorldService) HandleMapSearch(playerActor *playeractor.PlayerActor, req *clientpb.SlgMapSearchReq) {
	slgWorldService.slgWorldActionManager.HandleMapSearch(playerActor, req)
}

/*
功能: HandleMarchCreate 处理 14 种大地图行军出征请求
*/
func (slgWorldService *SlgWorldService) HandleMarchCreate(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchCreateReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchCreate(playerActor, req)
}

/*
功能: HandleMarchRedirect 处理大地图自由行军改道或战中拉扯换目标指令
*/
func (slgWorldService *SlgWorldService) HandleMarchRedirect(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchRedirectReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchRedirect(playerActor, req)
}

/*
功能: HandleMarchSpeedup 消耗行军加速道具缩短部队剩余行军耗时
*/
func (slgWorldService *SlgWorldService) HandleMarchSpeedup(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchSpeedupReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchSpeedup(playerActor, req)
}

/*
功能: HandleMarchRecall 处理行军或采集部队中途召回返城指令
*/
func (slgWorldService *SlgWorldService) HandleMarchRecall(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchRecallReq) {
	slgWorldService.slgWorldMarchManager.HandleMarchRecall(playerActor, req)
}

/*
功能: HandleScout 派遣高速斥候侦查目标城池或据点
*/
func (slgWorldService *SlgWorldService) HandleScout(playerActor *playeractor.PlayerActor, req *clientpb.SlgScoutReq) {
	slgWorldService.slgWorldMarchManager.HandleScout(playerActor, req)
}

/*
功能: HandleCityRelocate 处理玩家定点迁城或随机迁城请求
*/
func (slgWorldService *SlgWorldService) HandleCityRelocate(playerActor *playeractor.PlayerActor, req *clientpb.SlgCityRelocateReq) {
	slgWorldService.slgWorldActionManager.HandleCityRelocate(playerActor, req)
}

/*
功能: HandlePeaceShield 消耗和平护盾道具为主城开启免战保护
*/
func (slgWorldService *SlgWorldService) HandlePeaceShield(playerActor *playeractor.PlayerActor, req *clientpb.SlgPeaceShieldReq) {
	slgWorldService.slgWorldActionManager.HandlePeaceShield(playerActor, req)
}

/*
功能: HandleBookmarkOp 处理大地图坐标收藏夹增删查改请求
*/
func (slgWorldService *SlgWorldService) HandleBookmarkOp(playerActor *playeractor.PlayerActor, req *clientpb.SlgBookmarkOpReq) {
	slgWorldService.slgWorldActionManager.HandleBookmarkOp(playerActor, req)
}

/*
功能: HandleRallyList 查询本联盟当前进行中的全部集结列表
*/
func (slgWorldService *SlgWorldService) HandleRallyList(playerActor *playeractor.PlayerActor) {
	slgWorldService.slgWorldActionManager.HandleRallyList(playerActor)
}

/*
功能: HandleRallyCreate 创建联盟集结房间
*/
func (slgWorldService *SlgWorldService) HandleRallyCreate(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyCreateReq) {
	slgWorldService.slgWorldActionManager.HandleRallyCreate(playerActor, req)
}

/*
功能: HandleRallyJoin 派兵加入指定联盟集结房间
*/
func (slgWorldService *SlgWorldService) HandleRallyJoin(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyJoinReq) {
	slgWorldService.slgWorldActionManager.HandleRallyJoin(playerActor, req)
}

/*
功能: HandleRallyKickOrCancel 处理集结队长踢人或解散集结
*/
func (slgWorldService *SlgWorldService) HandleRallyKickOrCancel(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyKickOrCancelReq) {
	slgWorldService.slgWorldActionManager.HandleRallyKickOrCancel(playerActor, req)
}

/*
功能: HandleWonderInfo 查询大地图中央王座、关隘与圣坛等战略建筑占领归属信息
*/
func (slgWorldService *SlgWorldService) HandleWonderInfo(playerActor *playeractor.PlayerActor) {
	slgWorldService.slgWorldActionManager.HandleWonderInfo(playerActor)
}

/*
功能: HandleMonsterSiegeStart 处理怪物攻城 PvE 防守演练触发请求
*/
func (slgWorldService *SlgWorldService) HandleMonsterSiegeStart(playerActor *playeractor.PlayerActor, req *clientpb.SlgMonsterSiegeStartReq) {
	slgWorldService.slgWorldMarchManager.HandleMonsterSiegeStart(playerActor, req)
}

////////// SlgWorldCoordActor 邮箱路由回调 //////////

/*
功能: HandleEnsureWorldCity 在 SlgWorldCoordActor 内为玩家分配安全空地并协调目标 Region 建城
*/
func (slgWorldService *SlgWorldService) HandleEnsureWorldCity(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldEnsureCityAsk) (*rpcpb.SlgWorldEnsureCityAnswer, error) {
	return slgWorldService.slgWorldManager.HandleEnsureWorldCity(slgWorldCoordActor, ask)
}

/*
功能: HandleRemoveWorldCity 在 SlgWorldCoordActor 内摘除玩家主城路由索引并通知所在 Region 移除
*/
func (slgWorldService *SlgWorldService) HandleRemoveWorldCity(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRemoveCityAsk) (*rpcpb.SlgWorldRemoveCityAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRemoveWorldCity(slgWorldCoordActor, ask)
}

/*
功能: HandleSetWorldCityShadow 在 SlgWorldCoordActor 内设置或解除玩家主城的跨服虚影保护
*/
func (slgWorldService *SlgWorldService) HandleSetWorldCityShadow(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldSetShadowAsk) (*rpcpb.SlgWorldSetShadowAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSetWorldCityShadow(slgWorldCoordActor, ask)
}

/*
功能: HandleRelocateWorldCity 在 SlgWorldCoordActor 内协调旧块摘城与新块建城完成迁城
*/
func (slgWorldService *SlgWorldService) HandleRelocateWorldCity(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRelocateCityAsk) (*rpcpb.SlgWorldRelocateCityAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRelocateWorldCity(slgWorldCoordActor, ask)
}

/*
功能: HandleSyncWorldCityMeta 将玩家主城最新属性同步下发至对应大地图 Region
*/
func (slgWorldService *SlgWorldService) HandleSyncWorldCityMeta(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldSyncCityMetaAsk) (*rpcpb.SlgWorldSyncCityMetaAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSyncWorldCityMeta(slgWorldCoordActor, ask)
}

/*
功能: HandleSubscribeWorldViewport 协调玩家大地图视口订阅与 AOI 快照聚合
*/
func (slgWorldService *SlgWorldService) HandleSubscribeWorldViewport(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldViewportSubscribeAsk) (*rpcpb.SlgWorldViewportSubscribeAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSubscribeWorldViewport(slgWorldCoordActor, ask)
}

/*
功能: HandleQueryWorldObjDetail 跨 Region 定位并查询大地图静态实体详情
*/
func (slgWorldService *SlgWorldService) HandleQueryWorldObjDetail(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldObjDetailAsk) (*rpcpb.SlgWorldObjDetailAnswer, error) {
	return slgWorldService.slgWorldManager.HandleQueryWorldObjDetail(slgWorldCoordActor, ask)
}

/*
功能: HandleSearchNearestWorldObj 全图搜索符合类型与等级条件的最近大地图实体
*/
func (slgWorldService *SlgWorldService) HandleSearchNearestWorldObj(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldMapSearchAsk) (*rpcpb.SlgWorldMapSearchAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSearchNearestWorldObj(slgWorldCoordActor, ask)
}

/*
功能: HandleSpawnWorldTroop 按出征坐标路由并落位部队至对应 Region
*/
func (slgWorldService *SlgWorldService) HandleSpawnWorldTroop(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldSpawnTroopAsk) (*rpcpb.SlgWorldSpawnTroopAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSpawnWorldTroop(slgWorldCoordActor, ask)
}

/*
功能: HandleRedirectWorldTroop 向部队所在 Region 转发改道或战中换目标指令
*/
func (slgWorldService *SlgWorldService) HandleRedirectWorldTroop(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRedirectTroopAsk) (*rpcpb.SlgWorldRedirectTroopAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRedirectWorldTroop(slgWorldCoordActor, ask)
}

/*
功能: HandleSpeedupWorldTroop 向部队所在 Region 转发部队行军加速指令
*/
func (slgWorldService *SlgWorldService) HandleSpeedupWorldTroop(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldSpeedupTroopAsk) (*rpcpb.SlgWorldSpeedupTroopAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSpeedupWorldTroop(slgWorldCoordActor, ask)
}

/*
功能: HandleRecallWorldTroop 向部队所在 Region 转发单支部队召回返城指令
*/
func (slgWorldService *SlgWorldService) HandleRecallWorldTroop(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRecallTroopAsk) (*rpcpb.SlgWorldRecallTroopAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRecallWorldTroop(slgWorldCoordActor, ask)
}

/*
功能: HandleQueryWorldWonderInfo 汇总全服王座、关隘与圣坛占领信息
*/
func (slgWorldService *SlgWorldService) HandleQueryWorldWonderInfo(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldWonderInfoAsk) (*rpcpb.SlgWorldWonderInfoAnswer, error) {
	return slgWorldService.slgWorldManager.HandleQueryWorldWonderInfo(slgWorldCoordActor, ask)
}

/*
功能: HandlePlaceWorldAllianceFlag 在目标 Region 校验占地并放置联盟旗帜或要塞
*/
func (slgWorldService *SlgWorldService) HandlePlaceWorldAllianceFlag(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldPlaceFlagAsk) (*rpcpb.SlgWorldPlaceFlagAnswer, error) {
	return slgWorldService.slgWorldManager.HandlePlaceWorldAllianceFlag(slgWorldCoordActor, ask)
}

/*
功能: HandleCountPlayerWorldTroops 统计指定玩家在全图 36 块 Region 中的在外部队总数
*/
func (slgWorldService *SlgWorldService) HandleCountPlayerWorldTroops(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldCountTroopsAsk) (*rpcpb.SlgWorldCountTroopsAnswer, error) {
	return slgWorldService.slgWorldManager.HandleCountPlayerWorldTroops(slgWorldCoordActor, ask)
}

/*
功能: HandleRecallAllPlayerTroops 强制召回指定玩家在全图 36 块 Region 中的全部部队
*/
func (slgWorldService *SlgWorldService) HandleRecallAllPlayerTroops(slgWorldCoordActor *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRecallAllTroopsAsk) (*rpcpb.SlgWorldRecallAllTroopsAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRecallAllPlayerTroops(slgWorldCoordActor, ask)
}

/*
功能: HandleTickWorldMacroMap 执行大地图宏观定时巡检（向远景沙盘层玩家推送态势）
*/
func (slgWorldService *SlgWorldService) HandleTickWorldMacroMap(slgWorldCoordActor *worldactor.SlgWorldCoordActor, _ *rpcpb.SlgWorldMacroTickAsk) (*rpcpb.SlgWorldMacroTickAnswer, error) {
	return slgWorldService.slgWorldManager.HandleTickWorldMacroMap(slgWorldCoordActor)
}

/*
功能: HandleShutdownWorldCoord 优雅停服时关闭全局大地图协调者 SlgWorldCoordActor
*/
func (slgWorldService *SlgWorldService) HandleShutdownWorldCoord(slgWorldCoordActor *worldactor.SlgWorldCoordActor, _ *rpcpb.SlgWorldShutdownAsk) (*rpcpb.SlgWorldShutdownAnswer, error) {
	return slgWorldService.slgWorldManager.HandleShutdownWorldCoord(slgWorldCoordActor)
}
