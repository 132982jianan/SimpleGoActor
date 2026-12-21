import { simplegoactor } from '../proto/clientProto';

const ErrorCode = simplegoactor.client.ErrorCode;

const errorTextMap: Record<number, string> = {
  [ErrorCode.ERROR_CODE_OK]: '操作成功',
  [ErrorCode.ERROR_CODE_UNKNOWN]: '未知系统错误',
  [ErrorCode.ERROR_CODE_INVALID_PARAM]: '请求参数非法',
  [ErrorCode.ERROR_CODE_NOT_LOGGED_IN]: '尚未完成登录',
  [ErrorCode.ERROR_CODE_SERVICE_UNAVAILABLE]: '远端服务暂不可用，请稍后重试',
  [ErrorCode.ERROR_CODE_CONFIG_NOT_FOUND]: '策划配置项不存在',

  [ErrorCode.LOGIN_ALREADY_LOGIN]: '该账号已在其他设备登录，已触发互踢，请点击重新登录',
  [ErrorCode.LOGIN_INVALID_ACCOUNT]: '账号名不合法（1~64 字符）',
  [ErrorCode.LOGIN_SECTOR_NOT_FOUND]: '目标区服不存在或未开放',
  [ErrorCode.LOGIN_PLAYER_ALREADY_ONLINE]: '角色已在当前会话登录',
  [ErrorCode.LOGIN_TRANSFER_TOKEN_INVALID]: '切服一次性票据无效或已过期，请重新登录',
  [ErrorCode.LOGIN_KVK_DIRECT_FORBIDDEN]: 'KvK 跨服战场禁止无归属角色直接建角登录',
  [ErrorCode.LOGIN_PLAYER_TRANSFERRING]: '角色正在执行跨服搬迁，请稍候',

  [ErrorCode.BAG_ITEM_NOT_FOUND]: '道具不存在',
  [ErrorCode.BAG_ITEM_NOT_ENOUGH]: '道具数量不足',
  [ErrorCode.BAG_ITEM_NOT_USABLE]: '该道具不可手动使用',

  [ErrorCode.SLG_RES_NOT_ENOUGH]: '粮/木/石/金资源不足',
  [ErrorCode.SLG_BUILDING_MAX_LEVEL]: '该建筑已达最高等级',
  [ErrorCode.SLG_BUILDING_PREREQ_NOT_MET]: '主城大厅或前置建筑等级不足',
  [ErrorCode.SLG_QUEUE_BUSY]: '同类队列正忙，请等待完工或使用加速卡',
  [ErrorCode.SLG_QUEUE_NOT_FOUND]: '目标队列不存在或已完工',
  [ErrorCode.SLG_TECH_MAX_LEVEL]: '该科技已满级',
  [ErrorCode.SLG_TECH_PREREQ_NOT_MET]: '前置科技或学院等级不足',
  [ErrorCode.SLG_UNIT_LOCKED]: '该兵种尚未解锁',
  [ErrorCode.SLG_NO_WOUNDED_TROOPS]: '医院内暂无重伤兵',
  [ErrorCode.SLG_HERO_NOT_OWNED]: '尚未拥有该英雄',
  [ErrorCode.SLG_HERO_ALREADY_OWNED]: '已拥有该英雄',
  [ErrorCode.SLG_HERO_MAX_STAR]: '英雄已达最高星级',
  [ErrorCode.SLG_HERO_MAX_SKILL]: '英雄技能已满级',
  [ErrorCode.SLG_HERO_DEPLOYED]: '该英雄正在野外行军或战斗中',

  [ErrorCode.SLG_MARCH_LIMIT_REACHED]: '同时出征队列已达上限',
  [ErrorCode.SLG_TROOP_NOT_ENOUGH]: '主城空闲兵力不足或超出带兵上限',
  [ErrorCode.SLG_STAMINA_NOT_ENOUGH]: '领主体力不足，可使用体力药水或等待恢复',
  [ErrorCode.SLG_TARGET_INVALID]: '目标坐标不可达或实体不存在',
  [ErrorCode.SLG_TARGET_SHIELDED]: '目标主城正处于和平护盾或跨服虚影保护中',
  [ErrorCode.SLG_TARGET_IS_ALLY]: '不能攻击同联盟友军目标',
  [ErrorCode.SLG_TROOP_NOT_FOUND]: '目标在外部队不存在',
  [ErrorCode.SLG_RELOCATE_BLOCKED]: '目标坐标被地形或其他建筑阻挡无法落城',
  [ErrorCode.SLG_RELOCATE_HAS_MARCH]: '存在在外部队或集结时禁止迁城',
  [ErrorCode.SLG_RALLY_NOT_FOUND]: '集结不存在或已发车/解散',
  [ErrorCode.SLG_RALLY_FULL]: '集结兵力容量已满',
  [ErrorCode.SLG_RALLY_NO_PERMISSION]: '无权操作该集结',

  [ErrorCode.SLG_MIGRATE_SAME_SECTOR]: '不能迁往当前所在区服',
  [ErrorCode.SLG_MIGRATE_NEED_LEAVE_ALLIANCE]: '永久迁服前必须先退出当前联盟',
  [ErrorCode.SLG_MIGRATE_HAS_ACTIVE_MARCH]: '存在在外部队或集结，禁止迁服或进出 KvK',
  [ErrorCode.SLG_MIGRATE_COOLDOWN]: '迁服冷却时间尚未结束',
  [ErrorCode.SLG_MIGRATE_TARGET_HAS_ROLE]: '目标区服已存在本账号角色，禁止覆盖迁入',
  [ErrorCode.SLG_MIGRATE_TARGET_UNAVAILABLE]: '目标区服未开放迁入或节点不健康',
  [ErrorCode.SLG_MIGRATE_FORBIDDEN_IN_KVK]: '身处 KvK 跨服战场期间禁止永久迁服',
  [ErrorCode.SLG_KVK_NOT_FIGHTING]: '当前未处于 KvK 激战期（可通过 GM 面板推进至激战期）',
  [ErrorCode.SLG_KVK_ALREADY_IN]: '当前已身处 KvK 跨服战场',
  [ErrorCode.SLG_KVK_NOT_IN]: '当前不在 KvK 跨服战场中',

  [ErrorCode.ALLIANCE_NOT_FOUND]: '联盟不存在',
  [ErrorCode.ALLIANCE_ALREADY_IN]: '你已经加入了一个联盟',
  [ErrorCode.ALLIANCE_NOT_IN]: '你尚未加入任何联盟',
  [ErrorCode.ALLIANCE_NAME_EXISTS]: '本服已存在同名或同简称联盟',
  [ErrorCode.ALLIANCE_NAME_INVALID]: '联盟名称(2~16字)或简称(2~4字)长度不合法',
  [ErrorCode.ALLIANCE_FULL]: '联盟人数已满',
  [ErrorCode.ALLIANCE_NO_PERMISSION]: '联盟权限不足（需要 R4/R5）',
  [ErrorCode.ALLIANCE_LEADER_CANNOT_LEAVE]: '盟主退盟前请先转让盟主或清空成员',
  [ErrorCode.ALLIANCE_APPLY_NOT_FOUND]: '入盟申请记录不存在',
  [ErrorCode.ALLIANCE_HELP_ALREADY_SENT]: '该队列已发起过联盟求助',
  [ErrorCode.ALLIANCE_CROSS_SECTOR_FORBIDDEN]: '严禁跨区服加入他服联盟',
  [ErrorCode.ALLIANCE_FLAG_LIMIT_REACHED]: '联盟领地旗帜或要塞数量已达上限',

  [ErrorCode.MAIL_NOT_FOUND]: '邮件不存在',
  [ErrorCode.MAIL_ALREADY_CLAIMED]: '邮件附件已领取',
  [ErrorCode.MAIL_NO_ATTACHMENT]: '该邮件无可领取附件',

  [ErrorCode.RANK_TYPE_INVALID]: '排行榜类型非法',
  [ErrorCode.CHAT_CONTENT_INVALID]: '聊天内容为空或超出长度限制',
  [ErrorCode.CHAT_CHANNEL_FORBIDDEN]: '无权在该聊天频道发言（如未入盟）',
};

export function getErrorText(code: number | null | undefined, fallback = '请求失败'): string {
  if (code == null) {
    return fallback;
  }
  return errorTextMap[code] ?? `${fallback}（错误码 ${code}）`;
}
