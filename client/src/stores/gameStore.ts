import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import { simplegoactor } from '../proto/clientProto';
import { fetchGameEndpoint } from '../net/portalApi';
import { GameSocket } from '../net/gameSocket';
import { getErrorText } from '../net/errorText';

const pb = simplegoactor.client;
const MsgId = pb.MsgId;
const ErrorCode = pb.ErrorCode;

export interface PlayerProfile {
  playerId: string;
  account: string;
  nickname: string;
  beans: number;
  score: number;
  winCount: number;
  loseCount: number;
  drawCount: number;
  lastClaimDay: string;
  canClaimToday: boolean;
  matching: boolean;
  roomId: string;
}

export interface RoomPlayerView {
  playerId: string;
  nickname: string;
  score: number;
  color: number;
  online: boolean;
}

export interface MovePointView {
  row: number;
  col: number;
  color: number;
}

export interface GameOverView {
  roomId: string;
  reason: number;
  winnerColor: number;
  winnerPlayerId: string;
  winningLine: MovePointView[];
  myScoreDelta: number;
  myNewScore: number;
  myBeans: number;
}

export interface GomokuRoomState {
  roomId: string;
  boardSize: number;
  cells: number[];
  currentTurn: number;
  moveCount: number;
  lastMove: MovePointView | null;
  blackPlayer: RoomPlayerView | null;
  whitePlayer: RoomPlayerView | null;
  pendingDrawFromId: string;
  isReconnect: boolean;
  gameOver: GameOverView | null;
}

function toIdString(val: unknown): string {
  if (val === null || val === undefined) {
    return '0';
  }
  return String(val);
}

function toNumber(val: unknown): number {
  if (val === null || val === undefined) {
    return 0;
  }
  return Number(val);
}

export const useGameStore = defineStore('game', () => {
  const socket = new GameSocket();

  const phase = ref<'login' | 'lobby' | 'room'>('login');
  const connecting = ref(false);
  const connectedGateway = ref('');
  const statusBanner = ref('');
  const errorMessage = ref('');
  const toastMessage = ref('');

  const profile = ref<PlayerProfile | null>(null);
  const room = ref<GomokuRoomState | null>(null);
  const matchElapsedSec = ref(0);
  let matchTicker: number | null = null;
  let toastTimer: number | null = null;

  const myColor = computed(() => {
    if (!room.value || !profile.value) return pb.GomokuColor.GOMOKU_COLOR_NONE;
    if (room.value.blackPlayer?.playerId === profile.value.playerId) {
      return pb.GomokuColor.GOMOKU_COLOR_BLACK;
    }
    if (room.value.whitePlayer?.playerId === profile.value.playerId) {
      return pb.GomokuColor.GOMOKU_COLOR_WHITE;
    }
    return pb.GomokuColor.GOMOKU_COLOR_NONE;
  });

  const isMyTurn = computed(() => {
    if (!room.value || room.value.gameOver) return false;
    return room.value.currentTurn === myColor.value;
  });

  const incomingDrawOffer = computed(() => {
    if (!room.value || !profile.value || room.value.gameOver) return false;
    return (
      room.value.pendingDrawFromId !== '0' &&
      room.value.pendingDrawFromId !== profile.value.playerId
    );
  });

  const waitingDrawResponse = computed(() => {
    if (!room.value || !profile.value || room.value.gameOver) return false;
    return room.value.pendingDrawFromId === profile.value.playerId;
  });

  function showToast(msg: string) {
    toastMessage.value = msg;
    if (toastTimer !== null) {
      window.clearTimeout(toastTimer);
    }
    toastTimer = window.setTimeout(() => {
      toastMessage.value = '';
    }, 3500);
  }

  function startMatchTimer() {
    stopMatchTimer();
    matchElapsedSec.value = 0;
    matchTicker = window.setInterval(() => {
      matchElapsedSec.value += 1;
    }, 1000);
  }

  function stopMatchTimer() {
    if (matchTicker !== null) {
      window.clearInterval(matchTicker);
      matchTicker = null;
    }
  }

  // 注册下行推送监听
  socket.onPush((msgId, body) => {
    switch (msgId) {
      case MsgId.ACCOUNT_LOGOUT_PUSH: {
        const push = pb.AccountLogoutPush.decode(body);
        stopMatchTimer();
        errorMessage.value = push.message || '账号已登出';
        statusBanner.value = '';
        profile.value = null;
        room.value = null;
        phase.value = 'login';
        socket.disconnect('logout_push');
        break;
      }
      case MsgId.ACCOUNT_FAIL_PUSH: {
        const push = pb.AccountFailPush.decode(body);
        errorMessage.value = push.message || getErrorText(push.code);
        break;
      }
      case MsgId.PLAYER_INFO_PUSH: {
        const push = pb.PlayerInfoPush.decode(body);
        profile.value = {
          playerId: toIdString(push.player_id),
          account: push.account,
          nickname: push.nickname,
          beans: toNumber(push.beans),
          score: push.score,
          winCount: push.win_count,
          loseCount: push.lose_count,
          drawCount: push.draw_count,
          lastClaimDay: push.last_claim_day,
          canClaimToday: push.can_claim_today,
          matching: push.matching,
          roomId: toIdString(push.room_id),
        };
        if (push.matching) {
          if (matchTicker === null) startMatchTimer();
        } else {
          stopMatchTimer();
        }
        break;
      }
      case MsgId.PLAYER_LOGIN_FINISH_PUSH: {
        const push = pb.PlayerLoginFinishPush.decode(body);
        if (push.has_active_room) {
          showToast(`检测到未结束对局（房间 #${toIdString(push.active_room_id)}），正在自动重连...`);
        } else {
          phase.value = 'lobby';
        }
        break;
      }
      case MsgId.GOMOKU_MATCH_SUCCESS_PUSH: {
        const push = pb.GomokuMatchSuccessPush.decode(body);
        stopMatchTimer();
        const colorName =
          push.my_color === pb.GomokuColor.GOMOKU_COLOR_BLACK ? '黑棋（先手）' : '白棋（后手）';
        showToast(`匹配成功！房间 #${toIdString(push.room_id)}，您执${colorName}`);
        break;
      }
      case MsgId.GOMOKU_ROOM_SNAPSHOT_PUSH: {
        const push = pb.GomokuRoomSnapshotPush.decode(body);
        stopMatchTimer();
        const convertPlayer = (
          p: simplegoactor.client.IGomokuRoomPlayer | null | undefined,
        ): RoomPlayerView | null => {
          if (!p || !p.brief) return null;
          return {
            playerId: toIdString(p.brief.player_id),
            nickname: p.brief.nickname || `棋手${toIdString(p.brief.player_id)}`,
            score: p.brief.score ?? 1000,
            color: p.color ?? 0,
            online: Boolean(p.online),
          };
        };

        room.value = {
          roomId: toIdString(push.room_id),
          boardSize: push.board_size || 15,
          cells: Array.from(push.cells),
          currentTurn: push.current_turn,
          moveCount: push.move_count,
          lastMove:
            push.last_move && (push.last_move.row ?? -1) >= 0
              ? {
                  row: push.last_move.row ?? -1,
                  col: push.last_move.col ?? -1,
                  color: push.last_move.color ?? 0,
                }
              : null,
          blackPlayer: convertPlayer(push.black_player),
          whitePlayer: convertPlayer(push.white_player),
          pendingDrawFromId: toIdString(push.pending_draw_from_id),
          isReconnect: Boolean(push.is_reconnect),
          gameOver: null,
        };
        phase.value = 'room';
        if (push.is_reconnect) {
          showToast('已断线重连恢复棋局，请继续对弈');
        }
        break;
      }
      case MsgId.GOMOKU_MOVE_PUSH: {
        const push = pb.GomokuMovePush.decode(body);
        if (!room.value || room.value.roomId !== toIdString(push.room_id)) return;
        const idx = push.row * room.value.boardSize + push.col;
        const nextCells = room.value.cells.slice();
        nextCells[idx] = push.color;
        room.value.cells = nextCells;
        room.value.moveCount = push.move_count;
        room.value.currentTurn = push.next_turn;
        room.value.lastMove = {
          row: push.row,
          col: push.col,
          color: push.color,
        };
        room.value.pendingDrawFromId = '0';
        break;
      }
      case MsgId.GOMOKU_DRAW_OFFER_PUSH: {
        const push = pb.GomokuDrawOfferPush.decode(body);
        if (!room.value || room.value.roomId !== toIdString(push.room_id)) return;
        room.value.pendingDrawFromId = toIdString(push.from_player_id);
        showToast('对手向您发起了求和请求');
        break;
      }
      case MsgId.GOMOKU_DRAW_RESULT_PUSH: {
        const push = pb.GomokuDrawResultPush.decode(body);
        if (!room.value || room.value.roomId !== toIdString(push.room_id)) return;
        room.value.pendingDrawFromId = '0';
        if (push.accepted) {
          showToast('双方达成一致，本局和棋！');
        } else {
          showToast('求和请求已被拒绝，继续对弈');
        }
        break;
      }
      case MsgId.GOMOKU_PLAYER_STATUS_PUSH: {
        const push = pb.GomokuPlayerStatusPush.decode(body);
        if (!room.value || room.value.roomId !== toIdString(push.room_id)) return;
        const targetId = toIdString(push.player_id);
        if (room.value.blackPlayer?.playerId === targetId) {
          room.value.blackPlayer.online = push.online;
        }
        if (room.value.whitePlayer?.playerId === targetId) {
          room.value.whitePlayer.online = push.online;
        }
        showToast(push.online ? '对手已重连回到对局' : '对手暂时断线（对局保留，等待重连）');
        break;
      }
      case MsgId.GOMOKU_GAME_OVER_PUSH: {
        const push = pb.GomokuGameOverPush.decode(body);
        if (!room.value || room.value.roomId !== toIdString(push.room_id)) return;
        room.value.pendingDrawFromId = '0';
        room.value.gameOver = {
          roomId: toIdString(push.room_id),
          reason: push.reason,
          winnerColor: push.winner_color,
          winnerPlayerId: toIdString(push.winner_player_id),
          winningLine: (push.winning_line || []).map((movePoint) => ({
            row: movePoint.row ?? 0,
            col: movePoint.col ?? 0,
            color: movePoint.color ?? 0,
          })),
          myScoreDelta: push.my_score_delta,
          myNewScore: push.my_new_score,
          myBeans: toNumber(push.my_beans),
        };
        break;
      }
    }
  });

  socket.onDisconnect((reason) => {
    stopMatchTimer();
    if (phase.value !== 'login') {
      errorMessage.value = `与服务器断开连接（${reason}），重新登录可自动恢复未结束棋局`;
      phase.value = 'login';
      profile.value = null;
      room.value = null;
    }
  });

  async function loginWithAccount(account: string): Promise<void> {
    const trimmed = account.trim();
    if (!trimmed) {
      errorMessage.value = '请输入调试账号名';
      return;
    }
    connecting.value = true;
    errorMessage.value = '';
    statusBanner.value = '正在向 Portal 申请健康 Game 节点...';

    try {
      const endpoint = await fetchGameEndpoint();
      const wsHost = endpoint.ip === '0.0.0.0' ? window.location.hostname : endpoint.ip;
      connectedGateway.value = `${wsHost}:${endpoint.port}`;
      statusBanner.value = `正在与 ${connectedGateway.value} 进行 RSA/AES 加密握手...`;

      await socket.connect(wsHost, endpoint.port);

      statusBanner.value = '正在登录账号...';
      const accountReq = pb.AccountLoginReq.encode(
        pb.AccountLoginReq.create({
          login_type: pb.LoginType.LOGIN_TYPE_DEBUG,
          account: trimmed,
        }),
      ).finish();
      const accountRespBytes = await socket.request(
        MsgId.ACCOUNT_LOGIN_REQ,
        MsgId.ACCOUNT_LOGIN_RESP,
        accountReq,
      );
      const accountResp = pb.AccountLoginResp.decode(accountRespBytes);
      if (accountResp.code !== ErrorCode.ERROR_CODE_OK) {
        socket.disconnect('account_login_failed');
        errorMessage.value = getErrorText(accountResp.code);
        statusBanner.value = '';
        return;
      }

      statusBanner.value = '正在获取 1 服区服列表...';
      const sectorRespBytes = await socket.request(
        MsgId.SECTOR_LIST_REQ,
        MsgId.SECTOR_LIST_RESP,
        pb.SectorListReq.encode(pb.SectorListReq.create({})).finish(),
      );
      const sectorResp = pb.SectorListResp.decode(sectorRespBytes);
      if (sectorResp.code !== ErrorCode.ERROR_CODE_OK || sectorResp.sectors.length === 0) {
        socket.disconnect('sector_list_failed');
        errorMessage.value = getErrorText(sectorResp.code, '获取区服列表失败');
        statusBanner.value = '';
        return;
      }

      const sectorId = sectorResp.sectors[0].sector_id || 1;
      statusBanner.value = `正在登录 ${sectorResp.sectors[0].name || '1服'} 角色...`;
      const playerReq = pb.PlayerLoginReq.encode(
        pb.PlayerLoginReq.create({ sector_id: sectorId }),
      ).finish();
      const playerRespBytes = await socket.request(
        MsgId.PLAYER_LOGIN_REQ,
        MsgId.PLAYER_LOGIN_RESP,
        playerReq,
      );
      const playerResp = pb.PlayerLoginResp.decode(playerRespBytes);
      if (playerResp.code !== ErrorCode.ERROR_CODE_OK) {
        socket.disconnect('player_login_failed');
        errorMessage.value = getErrorText(playerResp.code, '角色登录失败');
        statusBanner.value = '';
        return;
      }

      statusBanner.value = '';
      if (phase.value === 'login') {
        phase.value = 'lobby';
      }
    } catch (err) {
      socket.disconnect('login_error');
      errorMessage.value = err instanceof Error ? err.message : String(err);
      statusBanner.value = '';
    } finally {
      connecting.value = false;
    }
  }

  async function claimDailyBeans(): Promise<void> {
    try {
      const respBytes = await socket.request(
        MsgId.DAILY_CLAIM_REQ,
        MsgId.DAILY_CLAIM_RESP,
        pb.DailyClaimReq.encode(pb.DailyClaimReq.create({})).finish(),
      );
      const resp = pb.DailyClaimResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code));
        return;
      }
      showToast(`每日领豆成功！+${toNumber(resp.claim_beans)} 欢乐豆`);
    } catch (err) {
      showToast(err instanceof Error ? err.message : '领豆请求失败');
    }
  }

  async function startMatch(): Promise<void> {
    try {
      const respBytes = await socket.request(
        MsgId.GOMOKU_MATCH_START_REQ,
        MsgId.GOMOKU_MATCH_START_RESP,
        pb.GomokuMatchStartReq.encode(pb.GomokuMatchStartReq.create({})).finish(),
      );
      const resp = pb.GomokuMatchStartResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code));
        return;
      }
      startMatchTimer();
      showToast(`已预扣 ${toNumber(resp.entry_fee)} 欢乐豆，正在全局匹配对手...`);
    } catch (err) {
      showToast(err instanceof Error ? err.message : '开始匹配失败');
    }
  }

  async function cancelMatch(): Promise<void> {
    try {
      const respBytes = await socket.request(
        MsgId.GOMOKU_MATCH_CANCEL_REQ,
        MsgId.GOMOKU_MATCH_CANCEL_RESP,
        pb.GomokuMatchCancelReq.encode(pb.GomokuMatchCancelReq.create({})).finish(),
      );
      const resp = pb.GomokuMatchCancelResp.decode(respBytes);
      stopMatchTimer();
      if (resp.code === ErrorCode.ERROR_CODE_OK && resp.refunded) {
        showToast(`已取消匹配，退还 ${toNumber(resp.refund_beans)} 欢乐豆`);
      } else {
        showToast(getErrorText(resp.code, '取消匹配未退豆'));
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : '取消匹配失败');
    }
  }

  async function sendMove(row: number, col: number): Promise<void> {
    if (!room.value || room.value.gameOver) return;
    try {
      const reqBytes = pb.GomokuMoveReq.encode(
        pb.GomokuMoveReq.create({
          room_id: room.value.roomId as unknown as number,
          row,
          col,
        }),
      ).finish();
      const respBytes = await socket.request(MsgId.GOMOKU_MOVE_REQ, MsgId.GOMOKU_MOVE_RESP, reqBytes);
      const resp = pb.GomokuMoveResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code));
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : '落子失败');
    }
  }

  async function sendResign(): Promise<void> {
    if (!room.value || room.value.gameOver) return;
    try {
      const reqBytes = pb.GomokuResignReq.encode(
        pb.GomokuResignReq.create({
          room_id: room.value.roomId as unknown as number,
        }),
      ).finish();
      const respBytes = await socket.request(MsgId.GOMOKU_RESIGN_REQ, MsgId.GOMOKU_RESIGN_RESP, reqBytes);
      const resp = pb.GomokuResignResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code));
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : '认输失败');
    }
  }

  async function sendDrawOffer(): Promise<void> {
    if (!room.value || room.value.gameOver || !profile.value) return;
    try {
      const reqBytes = pb.GomokuDrawOfferReq.encode(
        pb.GomokuDrawOfferReq.create({
          room_id: room.value.roomId as unknown as number,
        }),
      ).finish();
      const respBytes = await socket.request(
        MsgId.GOMOKU_DRAW_OFFER_REQ,
        MsgId.GOMOKU_DRAW_OFFER_RESP,
        reqBytes,
      );
      const resp = pb.GomokuDrawOfferResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code));
        return;
      }
      room.value.pendingDrawFromId = profile.value.playerId;
      showToast('已向对手发起求和，等待对方回应...');
    } catch (err) {
      showToast(err instanceof Error ? err.message : '发起求和失败');
    }
  }

  async function sendDrawRespond(accept: boolean): Promise<void> {
    if (!room.value || room.value.gameOver) return;
    try {
      const reqBytes = pb.GomokuDrawRespondReq.encode(
        pb.GomokuDrawRespondReq.create({
          room_id: room.value.roomId as unknown as number,
          accept,
        }),
      ).finish();
      const respBytes = await socket.request(
        MsgId.GOMOKU_DRAW_RESPOND_REQ,
        MsgId.GOMOKU_DRAW_RESPOND_RESP,
        reqBytes,
      );
      const resp = pb.GomokuDrawRespondResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code));
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : '回应求和失败');
    }
  }

  function returnToLobby(): void {
    room.value = null;
    phase.value = 'lobby';
  }

  function logout(): void {
    stopMatchTimer();
    socket.disconnect('user_logout');
    profile.value = null;
    room.value = null;
    phase.value = 'login';
    errorMessage.value = '';
    statusBanner.value = '';
  }

  return {
    phase,
    connecting,
    connectedGateway,
    statusBanner,
    errorMessage,
    toastMessage,
    profile,
    room,
    matchElapsedSec,
    myColor,
    isMyTurn,
    incomingDrawOffer,
    waitingDrawResponse,
    loginWithAccount,
    claimDailyBeans,
    startMatch,
    cancelMatch,
    sendMove,
    sendResign,
    sendDrawOffer,
    sendDrawRespond,
    returnToLobby,
    logout,
  };
});
