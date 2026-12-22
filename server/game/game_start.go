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
	alliancemgr "simplegoactor/server/game/modules/alliance/manager"
	"simplegoactor/server/game/modules/bag"
	baghandler "simplegoactor/server/game/modules/bag/handler"
	bagmgr "simplegoactor/server/game/modules/bag/manager"
	"simplegoactor/server/game/modules/chat"
	chathandler "simplegoactor/server/game/modules/chat/handler"
	chatmgr "simplegoactor/server/game/modules/chat/manager"
	"simplegoactor/server/game/modules/mail"
	mailhandler "simplegoactor/server/game/modules/mail/handler"
	mailmgr "simplegoactor/server/game/modules/mail/manager"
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
	"simplegoactor/server/game/modules/slgrallymgr"
	rallymgrmgr "simplegoactor/server/game/modules/slgrallymgr/manager"
	"simplegoactor/server/game/modules/slgtransfer"
	transferhandler "simplegoactor/server/game/modules/slgtransfer/handler"
	transfermgr "simplegoactor/server/game/modules/slgtransfer/manager"
	"simplegoactor/server/game/modules/slgworld"
	worldhandler "simplegoactor/server/game/modules/slgworld/handler"
	worldmgr "simplegoactor/server/game/modules/slgworld/manager"
)

/*
功能: Init 统一注册一服一进程 SLG Game 逻辑服全部单例与客户端协议路由到 DI 容器（零 init()，常规服与 KvK 服完全同构）
*/
func Init(container *di.Container) {
	dispatcher := &network.ClientMsgDispatcher{}

	container.Provide(
		////////// 1. 网络网关与客户端协议分发器（2）//////////
		dispatcher,                 //客户端上行协议 MsgId -> Handler 路由分发器
		&network.WSServerService{}, //WebSocket 长连接监听网关（RSA 握手 + AES 加密帧编解码）

		////////// 2. 会话、账号、玩家与背包领域（8）//////////
		&sessionmgr.SessionManager{}, //管理在线连接状态、心跳续期、帧下发与强制踢下线
		&session.SessionService{},    //客户端会话 SessionActor 对外唯一服务入口
		&playermgr.PlayerManager{},   //在 PlayerActor 内处理玩家加载、队列结算、归城入账与定时刷盘
		&player.PlayerService{},      //玩家 PlayerActor 对外唯一服务入口
		&accountmgr.AccountManager{}, //在 AccountActor 内处理直连登录、创角、跨服互踢与切服票据接管
		&account.AccountService{},    //账号 AccountActor 对外唯一服务入口
		&bagmgr.BagManager{},         //执行背包道具查询与资源箱、体力药水、护盾道具结算逻辑
		&bag.BagService{},            //背包与道具领域对外唯一服务入口

		////////// 3. SLG 内城养成领域（3）//////////
		&citymgr.SlgCityProtoManager{}, //将内城队列与统帅子文档转换为客户端 Protobuf 视图
		&citymgr.SlgCityManager{},      //在 PlayerActor 内执行建筑、科技、造兵、治疗、英雄与编队养成
		&slgcity.SlgCityService{},      //SLG 内城养成领域对外唯一服务入口

		////////// 4. SLG 大地图（单一 SlgMapActor + RallyMgr/Rally + 1Hz Battle）（14）//////////
		&battlemgr.SlgBattleManager{},     //在 SlgBattleActor 内执行 1Hz 实时回合制战斗、技能 Buff 与拉扯结算
		&slgbattle.SlgBattleService{},     //大地图实时战局 SlgBattleActor 对外唯一服务入口
		&rallymgrmgr.SlgRallyMgrManager{}, //在 SlgRallyMgrActor 内无锁维护单联盟活跃集结 ID 索引表
		&slgrallymgr.SlgRallyMgrService{}, //联盟集结索引 SlgRallyMgrActor 对外唯一服务入口
		&rallymgr.SlgRallyProtoManager{},  //统计集结兵力并组装客户端集结列表与详情 Protobuf
		&rallymgr.SlgRallyManager{},       //在 SlgRallyActor 内串行仲裁集结创建、加入、踢人退兵与到期发车
		&slgrally.SlgRallyService{},       //联盟集结 SlgRallyActor 对外唯一服务入口
		&worldmgr.SlgMapProtoManager{},    //将地图静态实体、行军部队与宏观沙盘转换为客户端 Protobuf
		&worldmgr.SlgMapPersistManager{},  //大地图 LF 风格纯内存写合并、I/D 零写抵消与错峰分页 BulkWrite 落盘器
		&worldmgr.SlgMapManager{},         //在唯一 SlgMapActor 内维护全图实体、主城打飞与 30×30 九宫格 AOI
		&worldmgr.SlgMapMarchManager{},    //在唯一 SlgMapActor 内驱动 2Hz 行军推进、抵达行为与战毕结算
		&worldmgr.SlgWorldMarchManager{},  //处理 PlayerActor 内 14 种出征行军、改道加速召回、斥候侦查与野怪攻城
		&worldmgr.SlgWorldActionManager{}, //处理 PlayerActor 内视口订阅、搜索、迁城护盾、书签奇观与集结交互
		&slgworld.SlgWorldService{},       //大地图 SlgMapActor 与客户端地图请求唯一服务入口

		////////// 5. 同构切服引擎（永久迁服 + KvK 进出）（2）//////////
		&transfermgr.SlgTransferManager{}, //执行玩家冻结、摘城/虚影、跨服接档与 30s 一次性切服票据签发
		&slgtransfer.SlgTransferService{}, //永久迁服与 KvK 跨服进出对外唯一服务入口

		////////// 6. 独立联盟代理、邮件代理、本服排行与聊天（9）//////////
		&alliancemgr.AllianceMemberManager{},  //执行联盟列表、详情、建盟、申请审批、退盟踢人与职级代理逻辑
		&alliancemgr.AllianceFeatureManager{}, //执行联盟互助、科技捐献与大地图领地旗帜建造代理逻辑
		&alliance.AllianceService{},           //独立联盟服代理领域对外唯一服务入口
		&mailmgr.MailManager{},                //执行跨服邮箱代理查询、已读、附件核销入包与删除逻辑
		&mail.MailService{},                   //战报与系统邮件代理领域对外唯一服务入口
		&rankmgr.RankManager{},                //在 ServerRankActor 内维护本服战力/击杀/联盟三榜跳表并定时落盘
		&rank.RankService{},                   //本服与跨服排行榜查询及积分上报服务入口
		&chatmgr.ChatManager{},                //在 ServerChatActor 内维护本服世界/联盟聊天历史与在线广播
		&chat.ChatService{},                   //本服、联盟与跨服聊天统一服务入口

		////////// 7. 本节点全部 ActorHandler 注册器（10）//////////
		&actorhandler.SessionActorHandler{},     //向 ActorManager 绑定 SessionActor 邮箱消息处理器
		&actorhandler.AccountActorHandler{},     //向 ActorManager 绑定 AccountActor 邮箱消息处理器
		&actorhandler.PlayerActorHandler{},      //向 ActorManager 绑定 PlayerActor 邮箱消息处理器
		&actorhandler.SlgMapActorHandler{},      //向 ActorManager 绑定唯一 SlgMapActor 邮箱消息处理器
		&actorhandler.SlgRallyMgrActorHandler{}, //向 ActorManager 绑定 SlgRallyMgrActor 邮箱消息处理器
		&actorhandler.SlgRallyActorHandler{},    //向 ActorManager 绑定 SlgRallyActor 邮箱消息处理器
		&actorhandler.SlgBattleActorHandler{},   //向 ActorManager 绑定 SlgBattleActor 邮箱消息处理器
		&actorhandler.SlgTransferActorHandler{}, //向 ActorManager 绑定 SlgTransferActor 邮箱消息处理器
		&actorhandler.RankActorHandler{},        //向 ActorManager 绑定 ServerRankActor 邮箱消息处理器
		&actorhandler.ChatActorHandler{},        //向 ActorManager 绑定 ServerChatActor 邮箱消息处理器

		////////// 8. 对外 gRPC 服务（1）//////////
		&gamerpc.GameRpcImpl{}, //Game 逻辑服对外 gRPC 接口实现（互踢、切服接档、推包、联盟回调与时钟同步）
	)

	// 统一绑定全部 57 个客户端上行协议 Handler（重复 MsgId 编译期报错，遗漏启动期强校验拦截）
	network.BindHandlers(container, dispatcher, map[clientpb.MsgId]any{
		////////// 登录与基础（2）//////////
		clientpb.MsgId_HEART_REQ:        &sessionhandler.MsgHeartHandler{},       //客户端心跳保活与服务器逻辑时钟校时
		clientpb.MsgId_PLAYER_LOGIN_REQ: &accounthandler.MsgPlayerLoginHandler{}, //账号直连登录、创角或切服票据无缝接管

		////////// 背包与道具（2）//////////
		clientpb.MsgId_BAG_INFO_REQ: &baghandler.MsgBagInfoHandler{}, //拉取玩家背包全部道具与数量快照
		clientpb.MsgId_ITEM_USE_REQ: &baghandler.MsgItemUseHandler{}, //使用资源箱、体力药水、护盾或加速等道具

		////////// SLG 内城养成（12）//////////
		clientpb.MsgId_SLG_CITY_INFO_REQ:        &cityhandler.MsgSlgCityInfoHandler{},        //拉取内城建筑、队列、兵力、英雄与属性完整快照
		clientpb.MsgId_SLG_RESOURCE_COLLECT_REQ: &cityhandler.MsgSlgResourceCollectHandler{}, //一键收取农田/伐木场/采石场/金矿离线产出
		clientpb.MsgId_SLG_BUILD_UPGRADE_REQ:    &cityhandler.MsgSlgBuildUpgradeHandler{},    //发起内城建筑升级并创建建筑计时队列
		clientpb.MsgId_SLG_QUEUE_SPEEDUP_REQ:    &cityhandler.MsgSlgQueueSpeedupHandler{},    //消耗加速道具缩减建筑/科技/练兵/治疗队列时间
		clientpb.MsgId_SLG_TECH_RESEARCH_REQ:    &cityhandler.MsgSlgTechResearchHandler{},    //发起学院科技研发并创建科研计时队列
		clientpb.MsgId_SLG_TRAIN_TROOP_REQ:      &cityhandler.MsgSlgTrainTroopHandler{},      //发起兵营多兵种训练并创建造兵队列
		clientpb.MsgId_SLG_HEAL_WOUNDED_REQ:     &cityhandler.MsgSlgHealWoundedHandler{},     //发起医院重伤兵治疗并创建治疗队列
		clientpb.MsgId_SLG_HERO_RECRUIT_REQ:     &cityhandler.MsgSlgHeroRecruitHandler{},     //消耗英雄信物招募新奇幻统帅
		clientpb.MsgId_SLG_HERO_UPGRADE_REQ:     &cityhandler.MsgSlgHeroUpgradeHandler{},     //消耗英雄经验书提升统帅等级与带兵上限
		clientpb.MsgId_SLG_HERO_STAR_UP_REQ:     &cityhandler.MsgSlgHeroStarUpHandler{},      //消耗信物提升统帅星级并强化基础属性
		clientpb.MsgId_SLG_HERO_SKILL_UP_REQ:    &cityhandler.MsgSlgHeroSkillUpHandler{},     //升级统帅主动或被动战斗技能等级
		clientpb.MsgId_SLG_FORMATION_SAVE_REQ:   &cityhandler.MsgSlgFormationSaveHandler{},   //保存或更新玩家常用出征英雄与兵力编队预设

		////////// SLG 大地图、集结与实时战斗（17）//////////
		clientpb.MsgId_SLG_VIEWPORT_SUBSCRIBE_REQ:  &worldhandler.MsgSlgViewportSubscribeHandler{}, //订阅大地图视口 AOI 网格并拉取实体与穿格行军线
		clientpb.MsgId_SLG_OBJ_DETAIL_REQ:          &worldhandler.MsgSlgObjDetailHandler{},         //查询大地图单个城池、矿点、野怪或奇观详情
		clientpb.MsgId_SLG_MAP_SEARCH_REQ:          &worldhandler.MsgSlgMapSearchHandler{},         //按类型与等级搜索附近最近的矿点或野怪坐标
		clientpb.MsgId_SLG_MARCH_CREATE_REQ:        &worldhandler.MsgSlgMarchCreateHandler{},       //校验兵力体力、A* 寻路并派兵出征（14 种行军）
		clientpb.MsgId_SLG_MARCH_REDIRECT_REQ:      &worldhandler.MsgSlgMarchRedirectHandler{},     //自由行军中途改道或战中拉扯切换目标
		clientpb.MsgId_SLG_MARCH_SPEEDUP_REQ:       &worldhandler.MsgSlgMarchSpeedupHandler{},      //消耗行军加速卷轴提升大地图部队行军速度
		clientpb.MsgId_SLG_MARCH_RECALL_REQ:        &worldhandler.MsgSlgMarchRecallHandler{},       //召回在外部队返城或强制脱战撤军
		clientpb.MsgId_SLG_SCOUT_REQ:               &worldhandler.MsgSlgScoutHandler{},             //派遣高速斥候侦查敌方城池或据点并回发侦查邮件
		clientpb.MsgId_SLG_CITY_RELOCATE_REQ:       &worldhandler.MsgSlgCityRelocateHandler{},      //消耗迁城令在本服执行随机迁城或定点迁城
		clientpb.MsgId_SLG_PEACE_SHIELD_REQ:        &worldhandler.MsgSlgPeaceShieldHandler{},       //消耗和平护盾道具为主城开启免战保护
		clientpb.MsgId_SLG_BOOKMARK_OP_REQ:         &worldhandler.MsgSlgBookmarkOpHandler{},        //增删查改玩家大地图坐标书签收藏夹
		clientpb.MsgId_SLG_RALLY_LIST_REQ:          &worldhandler.MsgSlgRallyListHandler{},         //拉取本联盟当前进行中的全部集结房间列表
		clientpb.MsgId_SLG_RALLY_CREATE_REQ:        &worldhandler.MsgSlgRallyCreateHandler{},       //发起联盟集结攻打 Boss/要塞/敌城并锁兵倒计时
		clientpb.MsgId_SLG_RALLY_JOIN_REQ:          &worldhandler.MsgSlgRallyJoinHandler{},         //派兵加入盟友发起的联盟集结房间
		clientpb.MsgId_SLG_RALLY_KICK_CANCEL_REQ:   &worldhandler.MsgSlgRallyKickCancelHandler{},   //集结队长踢出成员或取消集结并全额退兵
		clientpb.MsgId_SLG_WONDER_INFO_REQ:         &worldhandler.MsgSlgWonderInfoHandler{},        //查询全服王座、圣坛与关隘等战略奇观占领状态
		clientpb.MsgId_SLG_MONSTER_SIEGE_START_REQ: &worldhandler.MsgSlgMonsterSiegeStartHandler{}, //开启野怪攻城波次防守事件并刷出进攻怪群

		////////// SLG 永久迁服与 KvK 跨服战场（5）//////////
		clientpb.MsgId_SLG_MIGRATE_PREVIEW_REQ: &transferhandler.MsgSlgMigratePreviewHandler{}, //预览目标常规服永久迁服资格、冷却与道具校验
		clientpb.MsgId_SLG_MIGRATE_SERVER_REQ:  &transferhandler.MsgSlgMigrateServerHandler{},  //执行永久迁服（冻结摘城、跨服交接并重定向重连）
		clientpb.MsgId_SLG_KVK_INFO_REQ:        &transferhandler.MsgSlgKvkInfoHandler{},        //查询当前 KvK 赛季五阶段赛程与跨服积分概览
		clientpb.MsgId_SLG_KVK_ENTER_REQ:       &transferhandler.MsgSlgKvkEnterHandler{},       //原服留虚影并跨服进入 1001 KvK 战场建城作战
		clientpb.MsgId_SLG_KVK_EXIT_REQ:        &transferhandler.MsgSlgKvkExitHandler{},        //主动撤离 KvK 战场返乡回原服并解除主城虚影

		////////// 独立联盟系统（12）//////////
		clientpb.MsgId_ALLIANCE_LIST_REQ:         &alliancehandler.MsgAllianceListHandler{},        //分页或按关键字查询本区服全部联盟列表
		clientpb.MsgId_ALLIANCE_INFO_REQ:         &alliancehandler.MsgAllianceInfoHandler{},        //查询玩家当前所在联盟详情、成员、申请与日志
		clientpb.MsgId_ALLIANCE_CREATE_REQ:       &alliancehandler.MsgAllianceCreateHandler{},      //创建新联盟并初始化盟主身份与联盟属性
		clientpb.MsgId_ALLIANCE_APPLY_REQ:        &alliancehandler.MsgAllianceApplyHandler{},       //向目标联盟提交入盟申请
		clientpb.MsgId_ALLIANCE_APPROVE_REQ:      &alliancehandler.MsgAllianceApproveHandler{},     //联盟管理审批同意或拒绝玩家入盟申请
		clientpb.MsgId_ALLIANCE_LEAVE_KICK_REQ:   &alliancehandler.MsgAllianceLeaveKickHandler{},   //成员主动退盟、踢出成员或盟主解散联盟
		clientpb.MsgId_ALLIANCE_SET_RANK_REQ:     &alliancehandler.MsgAllianceSetRankHandler{},     //调整联盟成员阶级（R1~R5）与官员职位
		clientpb.MsgId_ALLIANCE_HELP_LIST_REQ:    &alliancehandler.MsgAllianceHelpListHandler{},    //拉取本联盟当前待加速帮助的队列列表
		clientpb.MsgId_ALLIANCE_HELP_REQUEST_REQ: &alliancehandler.MsgAllianceHelpRequestHandler{}, //将内城进行中的队列推送至联盟请求盟友帮助
		clientpb.MsgId_ALLIANCE_HELP_CLICK_REQ:   &alliancehandler.MsgAllianceHelpClickHandler{},   //一键帮助全部盟友队列并异步回推减时至其所在服
		clientpb.MsgId_ALLIANCE_TECH_DONATE_REQ:  &alliancehandler.MsgAllianceTechDonateHandler{},  //消耗资源向联盟科技捐献经验并全盟广播升级增益
		clientpb.MsgId_ALLIANCE_FLAG_BUILD_REQ:   &alliancehandler.MsgAllianceFlagBuildHandler{},   //在大地图指定坐标建造联盟领地旗帜或要塞

		////////// 战报与系统邮件（4）//////////
		clientpb.MsgId_MAIL_LIST_REQ:   &mailhandler.MsgMailListHandler{},   //按分类拉取玩家跨服邮件、战报与侦查报告列表
		clientpb.MsgId_MAIL_READ_REQ:   &mailhandler.MsgMailReadHandler{},   //标记单封或全部未读邮件为已读状态
		clientpb.MsgId_MAIL_CLAIM_REQ:  &mailhandler.MsgMailClaimHandler{},  //幂等领取单封或一键领取全部邮件附件道具
		clientpb.MsgId_MAIL_DELETE_REQ: &mailhandler.MsgMailDeleteHandler{}, //删除单封邮件或一键清理已读无附件邮件

		////////// 本服与跨服排行榜（1）//////////
		clientpb.MsgId_RANK_LIST_REQ: &rankhandler.MsgRankListHandler{}, //查询本服三榜或 KvK 跨服三榜实时 Top-N 排名

		////////// 本服/联盟/跨服聊天（2）//////////
		clientpb.MsgId_CHAT_HISTORY_REQ: &chathandler.MsgChatHistoryHandler{}, //拉取世界、联盟或跨服频道历史聊天记录
		clientpb.MsgId_CHAT_SEND_REQ:    &chathandler.MsgChatSendHandler{},    //发送世界、联盟或跨服频道实时聊天消息
	})
}
