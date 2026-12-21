package define

const (
	// 联盟跨服通知事件类型（clientpb.AllianceUpdatePush.EventType & rpcpb.GameAllianceNotifyAsk.EventType）
	AllianceEventJoinApproved int32 = 1 //入盟申请获批（同步联盟 ID/标签/联盟科技）
	AllianceEventKicked       int32 = 2 //被管理员移出联盟（清空联盟归属与科技加成）
	AllianceEventRankChanged  int32 = 3 //联盟职级（R1~R5）或官职发生变更
	AllianceEventHelpClicked  int32 = 4 //盟友点击互助加速（缩短队列 max(60秒, 剩余1%)）
	AllianceEventTechUpgraded int32 = 5 //联盟科技升级（全盟在线成员跨服重算属性面板）
	AllianceEventNewApply     int32 = 6 //收到新玩家入盟申请（通知在线 R4/R5 审批官）

	// 联盟成员职级常量（R1~R5）
	AllianceRankMin     int32 = 1 //普通成员最低职级 R1
	AllianceRankOfficer int32 = 4 //官员/副盟主职级 R4（具备审批、踢人与建筑权限）
	AllianceRankLeader  int32 = 5 //盟主最高职级 R5（具备解散、禅让与任免权限）

	// 联盟科技配置分类 ID（对应 TbSlgTechConfig.Category）
	TechCategoryAlliance int32 = 3 //联盟专属科技分类
)
