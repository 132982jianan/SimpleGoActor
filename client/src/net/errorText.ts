import { simplegoactor } from '../proto/clientProto';

const ErrorCode = simplegoactor.client.ErrorCode;

const errorTextMap: Record<number, string> = {
  [ErrorCode.ERROR_CODE_OK]: '操作成功',
  [ErrorCode.ERROR_CODE_UNKNOWN]: '未知系统错误',
  [ErrorCode.ERROR_CODE_INVALID_PARAM]: '请求参数非法',
  [ErrorCode.ERROR_CODE_NOT_LOGGED_IN]: '尚未完成登录',
  [ErrorCode.ERROR_CODE_SERVICE_UNAVAILABLE]: '服务端暂不可用，请稍后重试',

  [ErrorCode.LOGIN_ALREADY_LOGIN]: '该账号已在其他设备登录，已触发互踢，请点击重新登录',
  [ErrorCode.LOGIN_INVALID_ACCOUNT]: '账号名不合法（1~64 字符）',
  [ErrorCode.LOGIN_SECTOR_NOT_FOUND]: '目标区服不存在',
  [ErrorCode.LOGIN_PLAYER_ALREADY_ONLINE]: '角色已在当前会话登录',

  [ErrorCode.DAILY_ALREADY_CLAIMED]: '今日已领取过免费欢乐豆，明天再来吧',
  [ErrorCode.BEANS_NOT_ENOUGH]: '欢乐豆不足 50，请先领取每日欢乐豆',

  [ErrorCode.GOMOKU_ALREADY_MATCHING]: '当前已在匹配队列中',
  [ErrorCode.GOMOKU_NOT_MATCHING]: '当前不在匹配队列中（可能已成局）',
  [ErrorCode.GOMOKU_ALREADY_IN_ROOM]: '您当前已有未结束的五子棋对局',
  [ErrorCode.GOMOKU_NOT_IN_ROOM]: '当前不在五子棋对局房间中',
  [ErrorCode.GOMOKU_ROOM_NOT_FOUND]: '对局房间不存在或已结束',
  [ErrorCode.GOMOKU_NOT_YOUR_TURN]: '尚未轮到您落子',
  [ErrorCode.GOMOKU_CELL_OCCUPIED]: '该交叉点已有棋子',
  [ErrorCode.GOMOKU_GAME_ALREADY_OVER]: '本局棋已经结束',
  [ErrorCode.GOMOKU_DRAW_ALREADY_PENDING]: '当前已有待回应的求和请求',
  [ErrorCode.GOMOKU_DRAW_NOT_PENDING]: '当前没有待回应的求和请求',
  [ErrorCode.GOMOKU_DRAW_CANNOT_RESPOND_SELF]: '不能回应自己发起的求和',
};

export function getErrorText(code: number | null | undefined, fallback = '请求失败'): string {
  if (code == null) {
    return fallback;
  }
  return errorTextMap[code] ?? `${fallback}（错误码 ${code}）`;
}
