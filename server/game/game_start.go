package game

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	accounthandler "simplegoactor/server/game/modules/account/handler"
	accountmgr "simplegoactor/server/game/modules/account/manager"
	"simplegoactor/server/game/modules/actorhandler"
	"simplegoactor/server/game/modules/alliance"
	alliancehandler "simplegoactor/server/game/modules/alliance/handler"
	"simplegoactor/server/game/modules/bag"
	baghandler "simplegoactor/server/game/modules/bag/handler"
	"simplegoactor/server/game/modules/chat"
	chathandler "simplegoactor/server/game/modules/chat/handler"
	chatmgr "simplegoactor/server/game/modules/chat/manager"
	"simplegoactor/server/game/modules/mail"
	mailhandler "simplegoactor/server/game/modules/mail/handler"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	playermgr "simplegoactor/server/game/modules/player/manager"
	"simplegoactor/server/game/modules/rank"
	rankhandler "simplegoactor/server/game/modules/rank/handler"
	rankmgr "simplegoactor/server/game/modules/rank/manager"
	gamerpc "simplegoactor/server/game/modules/rpc"
	"simplegoactor/server/game/modules/session"
	sessionhandler "simplegoactor/server/game/modules/session/handler"
	sessionmgr "simplegoactor/server/game/modules/session/manager"
	"simplegoactor/server/game/modules/slgbattle"
	battlemgr "simplegoactor/server/game/modules/slgbattle/manager"
	"simplegoactor/server/game/modules/slgcity"
	cityhandler "simplegoactor/server/game/modules/slgcity/handler"
	citymgr "simplegoactor/server/game/modules/slgcity/manager"
	"simplegoactor/server/game/modules/slgrally"
	rallymgr "simplegoactor/server/game/modules/slgrally/manager"
	"simplegoactor/server/game/modules/slgregion"
	regionmgr "simplegoactor/server/game/modules/slgregion/manager"
	"simplegoactor/server/game/modules/slgtransfer"
	transferhandler "simplegoactor/server/game/modules/slgtransfer/handler"
	transfermgr "simplegoactor/server/game/modules/slgtransfer/manager"
	"simplegoactor/server/game/modules/slgworld"
	worldhandler "simplegoactor/server/game/modules/slgworld/handler"
	worldmgr "simplegoactor/server/game/modules/slgworld/manager"
)

/*
功能: RegisterGame 统一注册一服一进程 SLG Game 逻辑服全部单例与客户端协议路由到 DI 容器（零 init()，常规服与 KvK 服完全同构）
*/
func RegisterGame(container *di.Container) {
	dispatcher := &network.ClientMsgDispatcher{}

	container.Provide(
		// 1. 网络网关与客户端协议分发器
		dispatcher,
		&network.WSServerService{},

		// 2. 会话、账号与玩家基础领域
		&sessionmgr.SessionManager{},
		&session.SessionService{},
		&playermgr.PlayerManager{},
		&player.PlayerService{},
		&accountmgr.AccountManager{},
		&account.AccountService{},
		&bag.BagService{},

		// 3. SLG 内城养成领域
		&citymgr.SlgCityProtoManager{},
		&citymgr.SlgCityManager{},
		&slgcity.SlgCityService{},

		// 4. SLG 大地图（WorldCoord + 36 Region + Rally + 1Hz Battle）
		&battlemgr.SlgBattleManager{},
		&slgbattle.SlgBattleService{},
		&rallymgr.SlgRallyProtoManager{},
		&rallymgr.SlgRallyManager{},
		&slgrally.SlgRallyService{},
		&regionmgr.SlgRegionProtoManager{},
		&regionmgr.SlgRegionManager{},
		&slgregion.SlgRegionService{},
		&worldmgr.SlgWorldManager{},
		&slgworld.SlgWorldService{},

		// 5. 同构切服引擎（永久迁服 + KvK 进出）
		&transfermgr.SlgTransferManager{},
		&slgtransfer.SlgTransferService{},

		// 6. 独立联盟代理、邮件代理、本服跳表排行与世界聊天
		&alliance.AllianceService{},
		&mail.MailService{},
		&rankmgr.RankManager{},
		&rank.RankService{},
		&chatmgr.ChatManager{},
		&chat.ChatService{},

		// 7. 本节点全部 ActorHandler 注册器（自动触发 RegisterActorHandlers）
		&actorhandler.SessionActorHandler{},
		&actorhandler.AccountActorHandler{},
		&actorhandler.PlayerActorHandler{},
		&actorhandler.SlgActorHandlers{},

		// 8. 对外 gRPC 服务（自动挂载到 GRPCServer）
		&gamerpc.GameRpcImpl{},
	)

	// 统一绑定全部 49 个客户端上行协议 Handler（重复 MsgId 编译期报错，遗漏启动期强校验拦截）
	network.BindHandlers(container, dispatcher, map[clientpb.MsgId]any{
		// 登录与基础（2）
		clientpb.MsgId_HEART_REQ:        &sessionhandler.MsgHeartHandler{},
		clientpb.MsgId_PLAYER_LOGIN_REQ: &accounthandler.MsgPlayerLoginHandler{},

		// 背包与道具（2）
		clientpb.MsgId_BAG_INFO_REQ: &baghandler.MsgBagInfoHandler{},
		clientpb.MsgId_ITEM_USE_REQ: &baghandler.MsgItemUseHandler{},

		// SLG 内城养成（12）
		clientpb.MsgId_SLG_CITY_INFO_REQ:        &cityhandler.MsgSlgCityInfoHandler{},
		clientpb.MsgId_SLG_RESOURCE_COLLECT_REQ: &cityhandler.MsgSlgResourceCollectHandler{},
		clientpb.MsgId_SLG_BUILD_UPGRADE_REQ:    &cityhandler.MsgSlgBuildUpgradeHandler{},
		clientpb.MsgId_SLG_QUEUE_SPEEDUP_REQ:    &cityhandler.MsgSlgQueueSpeedupHandler{},
		clientpb.MsgId_SLG_TECH_RESEARCH_REQ:    &cityhandler.MsgSlgTechResearchHandler{},
		clientpb.MsgId_SLG_TRAIN_TROOP_REQ:      &cityhandler.MsgSlgTrainTroopHandler{},
		clientpb.MsgId_SLG_HEAL_WOUNDED_REQ:     &cityhandler.MsgSlgHealWoundedHandler{},
		clientpb.MsgId_SLG_HERO_RECRUIT_REQ:     &cityhandler.MsgSlgHeroRecruitHandler{},
		clientpb.MsgId_SLG_HERO_UPGRADE_REQ:     &cityhandler.MsgSlgHeroUpgradeHandler{},
		clientpb.MsgId_SLG_HERO_STAR_UP_REQ:     &cityhandler.MsgSlgHeroStarUpHandler{},
		clientpb.MsgId_SLG_HERO_SKILL_UP_REQ:    &cityhandler.MsgSlgHeroSkillUpHandler{},
		clientpb.MsgId_SLG_FORMATION_SAVE_REQ:   &cityhandler.MsgSlgFormationSaveHandler{},

		// SLG 大地图、集结与实时战斗（17）
		clientpb.MsgId_SLG_VIEWPORT_SUBSCRIBE_REQ:  &worldhandler.MsgSlgViewportSubscribeHandler{},
		clientpb.MsgId_SLG_OBJ_DETAIL_REQ:          &worldhandler.MsgSlgObjDetailHandler{},
		clientpb.MsgId_SLG_MAP_SEARCH_REQ:          &worldhandler.MsgSlgMapSearchHandler{},
		clientpb.MsgId_SLG_MARCH_CREATE_REQ:        &worldhandler.MsgSlgMarchCreateHandler{},
		clientpb.MsgId_SLG_MARCH_REDIRECT_REQ:      &worldhandler.MsgSlgMarchRedirectHandler{},
		clientpb.MsgId_SLG_MARCH_SPEEDUP_REQ:       &worldhandler.MsgSlgMarchSpeedupHandler{},
		clientpb.MsgId_SLG_MARCH_RECALL_REQ:        &worldhandler.MsgSlgMarchRecallHandler{},
		clientpb.MsgId_SLG_SCOUT_REQ:               &worldhandler.MsgSlgScoutHandler{},
		clientpb.MsgId_SLG_CITY_RELOCATE_REQ:       &worldhandler.MsgSlgCityRelocateHandler{},
		clientpb.MsgId_SLG_PEACE_SHIELD_REQ:        &worldhandler.MsgSlgPeaceShieldHandler{},
		clientpb.MsgId_SLG_BOOKMARK_OP_REQ:         &worldhandler.MsgSlgBookmarkOpHandler{},
		clientpb.MsgId_SLG_RALLY_LIST_REQ:          &worldhandler.MsgSlgRallyListHandler{},
		clientpb.MsgId_SLG_RALLY_CREATE_REQ:        &worldhandler.MsgSlgRallyCreateHandler{},
		clientpb.MsgId_SLG_RALLY_JOIN_REQ:          &worldhandler.MsgSlgRallyJoinHandler{},
		clientpb.MsgId_SLG_RALLY_KICK_CANCEL_REQ:   &worldhandler.MsgSlgRallyKickCancelHandler{},
		clientpb.MsgId_SLG_WONDER_INFO_REQ:         &worldhandler.MsgSlgWonderInfoHandler{},
		clientpb.MsgId_SLG_MONSTER_SIEGE_START_REQ: &worldhandler.MsgSlgMonsterSiegeStartHandler{},

		// SLG 永久迁服与 KvK 跨服战场（5）
		clientpb.MsgId_SLG_MIGRATE_PREVIEW_REQ: &transferhandler.MsgSlgMigratePreviewHandler{},
		clientpb.MsgId_SLG_MIGRATE_SERVER_REQ:  &transferhandler.MsgSlgMigrateServerHandler{},
		clientpb.MsgId_SLG_KVK_INFO_REQ:        &transferhandler.MsgSlgKvkInfoHandler{},
		clientpb.MsgId_SLG_KVK_ENTER_REQ:       &transferhandler.MsgSlgKvkEnterHandler{},
		clientpb.MsgId_SLG_KVK_EXIT_REQ:        &transferhandler.MsgSlgKvkExitHandler{},

		// 独立联盟系统（12）
		clientpb.MsgId_ALLIANCE_LIST_REQ:         &alliancehandler.MsgAllianceListHandler{},
		clientpb.MsgId_ALLIANCE_INFO_REQ:         &alliancehandler.MsgAllianceInfoHandler{},
		clientpb.MsgId_ALLIANCE_CREATE_REQ:       &alliancehandler.MsgAllianceCreateHandler{},
		clientpb.MsgId_ALLIANCE_APPLY_REQ:        &alliancehandler.MsgAllianceApplyHandler{},
		clientpb.MsgId_ALLIANCE_APPROVE_REQ:      &alliancehandler.MsgAllianceApproveHandler{},
		clientpb.MsgId_ALLIANCE_LEAVE_KICK_REQ:   &alliancehandler.MsgAllianceLeaveKickHandler{},
		clientpb.MsgId_ALLIANCE_SET_RANK_REQ:     &alliancehandler.MsgAllianceSetRankHandler{},
		clientpb.MsgId_ALLIANCE_HELP_LIST_REQ:    &alliancehandler.MsgAllianceHelpListHandler{},
		clientpb.MsgId_ALLIANCE_HELP_REQUEST_REQ: &alliancehandler.MsgAllianceHelpRequestHandler{},
		clientpb.MsgId_ALLIANCE_HELP_CLICK_REQ:   &alliancehandler.MsgAllianceHelpClickHandler{},
		clientpb.MsgId_ALLIANCE_TECH_DONATE_REQ:  &alliancehandler.MsgAllianceTechDonateHandler{},
		clientpb.MsgId_ALLIANCE_FLAG_BUILD_REQ:   &alliancehandler.MsgAllianceFlagBuildHandler{},

		// 战报与系统邮件（4）
		clientpb.MsgId_MAIL_LIST_REQ:   &mailhandler.MsgMailListHandler{},
		clientpb.MsgId_MAIL_READ_REQ:   &mailhandler.MsgMailReadHandler{},
		clientpb.MsgId_MAIL_CLAIM_REQ:  &mailhandler.MsgMailClaimHandler{},
		clientpb.MsgId_MAIL_DELETE_REQ: &mailhandler.MsgMailDeleteHandler{},

		// 本服与跨服排行榜（1）
		clientpb.MsgId_RANK_LIST_REQ: &rankhandler.MsgRankListHandler{},

		// 本服/联盟/跨服聊天（2）
		clientpb.MsgId_CHAT_HISTORY_REQ: &chathandler.MsgChatHistoryHandler{},
		clientpb.MsgId_CHAT_SEND_REQ:    &chathandler.MsgChatSendHandler{},
	})
}
