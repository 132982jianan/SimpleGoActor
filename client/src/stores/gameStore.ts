import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import { simplegoactor } from '../proto/clientProto';
import { GameSocket } from '../net/gameSocket';
import { getErrorText } from '../net/errorText';
import {
  portalAccountLogin,
  fetchSectors,
  gmClockAdvance,
  gmKvkAdvance,
  gmPlayerGrant,
  fetchClusterStatus,
  type SectorRouteItem,
  type ClusterStatusResponse,
} from '../net/portalApi';
import { useSlgStore } from './slgStore';

const C = simplegoactor.client;
const MsgId = C.MsgId;
const ErrorCode = C.ErrorCode;

export interface PlayerBriefView {
  playerId: string;
  account: string;
  nickname: string;
  homeSectorId: number;
  currentServerId: number;
  allianceId: string;
  allianceTag: string;
  castleLevel: number;
  power: number;
}

export interface AllianceBriefView {
  allianceId: string;
  sectorId: number;
  name: string;
  tag: string;
  notice: string;
  leaderId: string;
  leaderName: string;
  memberCount: number;
  maxMembers: number;
  power: number;
}

export interface AllianceDetailView {
  brief: AllianceBriefView;
  level: number;
  territoryCount: number;
  territoryLimit: number;
  techLevels: Record<number, number>;
  techExp: Record<number, number>;
  members: Array<{
    playerId: string;
    nickname: string;
    rank: number;
    officialType: number;
    power: number;
    donatePoints: number;
    currentServerId: number;
    online: boolean;
  }>;
  applies: Array<{
    playerId: string;
    nickname: string;
    power: number;
    message: string;
    appliedAt: number;
  }>;
  logs: Array<{ createdAt: number; content: string }>;
}

export interface AllianceHelpView {
  helpId: string;
  playerId: string;
  nickname: string;
  queueId: string;
  queueType: number;
  helpCount: number;
  maxHelpCount: number;
}

export interface MailItemView {
  mailId: string;
  category: number;
  title: string;
  content: string;
  reportJson: string;
  attachments: Array<{ itemId: number; count: number }>;
  read: boolean;
  claimed: boolean;
  createdAt: number;
  expireAt: number;
}

export interface RankEntryView {
  rank: number;
  entityId: string;
  name: string;
  tag: string;
  sectorId: number;
  score: number;
  updatedAt: number;
}

export interface ChatMessageView {
  msgId: string;
  channel: number;
  senderId: string;
  senderName: string;
  senderSector: number;
  allianceTag: string;
  content: string;
  sentAtMs: number;
}

function mapBrief(raw: simplegoactor.client.IPlayerBrief | null | undefined): PlayerBriefView {
  return {
    playerId: String(raw?.player_id ?? '0'),
    account: raw?.account || '',
    nickname: raw?.nickname || '',
    homeSectorId: Number(raw?.home_sector_id ?? 1),
    currentServerId: Number(raw?.current_server_id ?? 1),
    allianceId: String(raw?.alliance_id ?? '0'),
    allianceTag: raw?.alliance_tag || '',
    castleLevel: Number(raw?.castle_level ?? 1),
    power: Number(raw?.power ?? 0),
  };
}

function mapAllianceBrief(raw: simplegoactor.client.IAllianceBrief | null | undefined): AllianceBriefView {
  return {
    allianceId: String(raw?.alliance_id ?? '0'),
    sectorId: Number(raw?.sector_id ?? 1),
    name: raw?.name || '',
    tag: raw?.tag || '',
    notice: raw?.notice || '',
    leaderId: String(raw?.leader_id ?? '0'),
    leaderName: raw?.leader_name || '',
    memberCount: Number(raw?.member_count ?? 0),
    maxMembers: Number(raw?.max_members ?? 50),
    power: Number(raw?.power ?? 0),
  };
}

function mapAllianceDetail(raw: simplegoactor.client.IAllianceDetail | null | undefined): AllianceDetailView | null {
  if (!raw || !raw.brief || Number(raw.brief.alliance_id ?? 0) <= 0) return null;
  const techLevels: Record<number, number> = {};
  for (const [k, v] of Object.entries(raw.tech_levels ?? {})) techLevels[Number(k)] = Number(v ?? 0);
  const techExp: Record<number, number> = {};
  for (const [k, v] of Object.entries(raw.tech_exp ?? {})) techExp[Number(k)] = Number(v ?? 0);
  return {
    brief: mapAllianceBrief(raw.brief),
    level: Number(raw.level ?? 1),
    territoryCount: Number(raw.territory_count ?? 0),
    territoryLimit: Number(raw.territory_limit ?? 20),
    techLevels,
    techExp,
    members: (raw.members ?? []).map((m) => ({
      playerId: String(m.player_id ?? '0'),
      nickname: m.nickname || '',
      rank: Number(m.rank ?? 1),
      officialType: Number(m.official_type ?? 0),
      power: Number(m.power ?? 0),
      donatePoints: Number(m.donate_points ?? 0),
      currentServerId: Number(m.current_server_id ?? 1),
      online: Boolean(m.online),
    })),
    applies: (raw.applies ?? []).map((a) => ({
      playerId: String(a.player_id ?? '0'),
      nickname: a.nickname || '',
      power: Number(a.power ?? 0),
      message: a.message || '',
      appliedAt: Number(a.applied_at ?? 0),
    })),
    logs: (raw.logs ?? []).map((l) => ({
      createdAt: Number(l.created_at ?? 0),
      content: l.content || '',
    })),
  };
}

function mapMailItem(raw: simplegoactor.client.IMailItem): MailItemView {
  return {
    mailId: String(raw.mail_id ?? '0'),
    category: Number(raw.category ?? 1),
    title: raw.title || '',
    content: raw.content || '',
    reportJson: raw.report_json || '',
    attachments: (raw.attachments ?? []).map((a) => ({
      itemId: Number(a.item_id ?? 0),
      count: Number(a.count ?? 0),
    })),
    read: Boolean(raw.read),
    claimed: Boolean(raw.claimed),
    createdAt: Number(raw.created_at ?? 0),
    expireAt: Number(raw.expire_at ?? 0),
  };
}

function mapChatMsg(raw: simplegoactor.client.IChatMessage): ChatMessageView {
  return {
    msgId: raw.msg_id || `${Date.now()}_${Math.random()}`,
    channel: Number(raw.channel ?? 1),
    senderId: String(raw.sender_id ?? '0'),
    senderName: raw.sender_name || '',
    senderSector: Number(raw.sender_sector ?? 1),
    allianceTag: raw.alliance_tag || '',
    content: raw.content || '',
    sentAtMs: Number(raw.sent_at_ms ?? Date.now()),
  };
}

export const useGameStore = defineStore('game', () => {
  const socket = new GameSocket();

  const phase = ref<'login' | 'world'>('login');
  const loginStage = ref<'account' | 'sector'>('account');
  const account = ref(localStorage.getItem('sga_account') || '');
  const nickname = ref('');
  const sectors = ref<SectorRouteItem[]>([]);
  const sectorsLoaded = ref(false);
  const clusterReady = ref(false);
  const loading = ref(false);

  const brief = ref<PlayerBriefView | null>(null);
  const currentServerId = ref(1);
  const isKvkServer = ref(false);
  const serverTimeOffsetMs = ref(0);

  // 同构切服云层转场状态
  const redirecting = ref(false);
  const redirectNotice = ref('');

  // 全局提示
  const toastMessage = ref('');
  let toastTimer: number | null = null;

  // 背包、联盟、邮件、排行、聊天状态
  const bagItems = ref<Record<number, number>>({});
  const allianceList = ref<AllianceBriefView[]>([]);
  const allianceDetail = ref<AllianceDetailView | null>(null);
  const allianceHelps = ref<AllianceHelpView[]>([]);
  const mails = ref<MailItemView[]>([]);
  const unreadMailCount = ref(0);
  const rankEntries = ref<RankEntryView[]>([]);
  const myRankEntry = ref<RankEntryView | null>(null);
  const currentRankType = ref(1);
  const chatMessages = ref<Record<number, ChatMessageView[]>>({ 1: [], 2: [], 3: [] });
  const marqueeText = ref('');
  let marqueeTimer = 0;
  const clusterStatus = ref<ClusterStatusResponse | null>(null);

  function showMarquee(text: string, durationMs = 12000) {
    marqueeText.value = text;
    if (marqueeTimer) window.clearTimeout(marqueeTimer);
    marqueeTimer = window.setTimeout(() => {
      marqueeText.value = '';
    }, durationMs);
  }

  const myPlayerId = computed(() => brief.value?.playerId || '');
  const myAllianceId = computed(() => {
    const id = brief.value?.allianceId || '0';
    return id === '0' ? '' : id;
  });

  function showToast(msg: string, durationMs = 3200): void {
    toastMessage.value = msg;
    if (toastTimer !== null) window.clearTimeout(toastTimer);
    toastTimer = window.setTimeout(() => {
      toastMessage.value = '';
      toastTimer = null;
    }, durationMs);
  }

  function syncServerTime(serverTimeMs: number): void {
    if (serverTimeMs > 0) {
      serverTimeOffsetMs.value = serverTimeMs - Date.now();
    }
  }

  function logicalNowMs(): number {
    return Date.now() + serverTimeOffsetMs.value;
  }

  // 注册底层 WS 事件监听
  socket.onServerTime((st) => syncServerTime(st));

  socket.onDisconnect((reason) => {
    if (redirecting.value) {
      return;
    }
    if (phase.value === 'world') {
      showToast(`与游戏服断开连接：${reason}`, 4500);
      phase.value = 'login';
    }
  });

  socket.onPush((msgId, body) => {
    const slg = useSlgStore();
    try {
      switch (msgId) {
        case MsgId.PLAYER_INFO_PUSH: {
          const push = C.PlayerInfoPush.decode(body);
          if (push.brief) brief.value = mapBrief(push.brief);
          syncServerTime(Number(push.server_time_ms || 0));
          break;
        }
        case MsgId.ACCOUNT_KICKED_PUSH: {
          const push = C.AccountKickedPush.decode(body);
          if (Number(push.reason) === C.LogoutReason.LOGOUT_SERVER_TRANSFER || redirecting.value) {
            return;
          }
          showToast(push.message || '账号已在其他设备登录或服务器维护', 5000);
          socket.disconnect('kicked');
          phase.value = 'login';
          break;
        }
        case MsgId.SLG_SERVER_REDIRECT_PUSH: {
          const push = C.SlgServerRedirectPush.decode(body);
          void executeSeamlessRedirect(push);
          break;
        }
        case MsgId.CLOCK_SYNC_PUSH: {
          const push = C.ClockSyncPush.decode(body);
          syncServerTime(Number(push.server_time_ms || 0));
          showToast('集群逻辑时钟已同步推进');
          break;
        }
        case MsgId.BAG_UPDATE_PUSH: {
          const push = C.BagUpdatePush.decode(body);
          const next = { ...bagItems.value };
          for (const st of push.changed_items ?? []) {
            const id = Number(st.item_id ?? 0);
            const cnt = Number(st.count ?? 0);
            if (cnt <= 0) delete next[id];
            else next[id] = cnt;
          }
          bagItems.value = next;
          break;
        }
        case MsgId.ALLIANCE_UPDATE_PUSH: {
          const push = C.AllianceUpdatePush.decode(body);
          if (push.alliance && Number(push.alliance.brief?.alliance_id ?? 0) > 0) {
            allianceDetail.value = mapAllianceDetail(push.alliance);
            if (brief.value && allianceDetail.value) {
              brief.value = {
                ...brief.value,
                allianceId: allianceDetail.value.brief.allianceId,
                allianceTag: allianceDetail.value.brief.tag,
              };
            }
          } else if (Number(push.event_type) === 2) {
            allianceDetail.value = null;
            if (brief.value) {
              brief.value = { ...brief.value, allianceId: '0', allianceTag: '' };
            }
          }
          if (push.notice) showToast(push.notice);
          break;
        }
        case MsgId.MAIL_NEW_PUSH: {
          const push = C.MailNewPush.decode(body);
          if (push.mail) {
            const item = mapMailItem(push.mail);
            mails.value = [item, ...mails.value.filter((m) => m.mailId !== item.mailId)];
          }
          if (Number(push.unread_count ?? 0) > 0) {
            unreadMailCount.value = Number(push.unread_count);
          } else {
            unreadMailCount.value += 1;
          }
          showToast(`收到新邮件：${push.mail?.title || '战报通知'}`);
          break;
        }
        case MsgId.CHAT_MSG_PUSH: {
          const push = C.ChatMsgPush.decode(body);
          if (push.message) {
            const m = mapChatMsg(push.message);
            const arr = chatMessages.value[m.channel] ?? [];
            if (!arr.some((x) => x.msgId === m.msgId)) {
              chatMessages.value = {
                ...chatMessages.value,
                [m.channel]: [...arr.slice(-79), m],
              };
              if (m.msgId.startsWith('bulletin-') || m.senderName === '【系统公告】') {
                showMarquee(`📢 ${m.content}`);
              }
            }
          }
          break;
        }
        default:
          slg.handleSlgPush(msgId, body);
          break;
      }
    } catch (err) {
      console.error('[gameStore] decode push failed msgId=' + msgId, err);
    }
  });

  // ==================== Portal 选服 & 登录 & 同构切服无缝重连 ====================

  async function loginAccount(acc?: string): Promise<boolean> {
    const targetAcc = (acc ?? account.value).trim();
    if (!targetAcc) {
      showToast('请输入登录账号');
      return false;
    }
    account.value = targetAcc;
    localStorage.setItem('sga_account', targetAcc);
    loading.value = true;
    try {
      const loginResp = await portalAccountLogin(targetAcc);
      account.value = loginResp.account || targetAcc;
      clusterReady.value = Boolean(loginResp.clusterReady);
      syncServerTime(loginResp.serverTimeMs);
      loginStage.value = 'sector';
      sectors.value = [];
      sectorsLoaded.value = false;
      // 登录成功后，单独调用服务器列表协议 GET /api/sectors?account=xxx 查询各服是否有角色
      await loadSectors(account.value);
      return true;
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
      return false;
    } finally {
      loading.value = false;
    }
  }

  function switchAccount(): void {
    loginStage.value = 'account';
    sectors.value = [];
    sectorsLoaded.value = false;
    nickname.value = '';
  }

  async function loadSectors(acc?: string): Promise<void> {
    const targetAcc = (acc ?? account.value).trim();
    if (!targetAcc) return;
    account.value = targetAcc;
    localStorage.setItem('sga_account', targetAcc);
    loading.value = true;
    try {
      const resp = await fetchSectors(targetAcc);
      sectors.value = resp.sectors || [];
      sectorsLoaded.value = true;
      clusterReady.value = Boolean(resp.clusterReady);
      syncServerTime(resp.serverTimeMs);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
    } finally {
      loading.value = false;
    }
  }

  async function enterSector(sector: SectorRouteItem): Promise<void> {
    if (!sector.healthy || !sector.connectWsUrl) {
      showToast(`${sector.name} 当前不可用，请先确认 14 容器集群已就绪`);
      return;
    }
    const acc = account.value.trim();
    if (!acc) {
      showToast('请输入调试账号');
      return;
    }
    localStorage.setItem('sga_account', acc);
    loading.value = true;
    try {
      const slg = useSlgStore();
      slg.resetWorldState();
      await socket.connectUrl(sector.connectWsUrl);

      const reqBytes = C.PlayerLoginReq.encode(
        C.PlayerLoginReq.create({
          account: acc,
          home_sector_id: sector.sectorId,
          nickname: nickname.value.trim(),
        }),
      ).finish();
      const respBytes = await socket.request(MsgId.PLAYER_LOGIN_REQ, MsgId.PLAYER_LOGIN_RESP, reqBytes);
      const resp = C.PlayerLoginResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        socket.disconnect('login_failed');
        showToast(getErrorText(resp.code, '登录失败'));
        return;
      }
      if (resp.brief) brief.value = mapBrief(resp.brief);
      currentServerId.value = Number(resp.current_server_id || sector.currentServerId);
      isKvkServer.value = Boolean(resp.is_kvk_server);
      syncServerTime(Number(resp.server_time_ms || 0));
      phase.value = 'world';

      // 拉取首屏完整内城/背包/邮件/联盟/KvK 数据
      await bootstrapWorldData();
      showToast(
        isKvkServer.value
          ? `已接入 KvK 跨服战场（S${currentServerId.value}）`
          : `欢迎来到 ${sector.name}（S${currentServerId.value}）`,
      );
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
    } finally {
      loading.value = false;
    }
  }

  async function executeSeamlessRedirect(push: simplegoactor.client.SlgServerRedirectPush): Promise<void> {
    if (redirecting.value) return;
    redirecting.value = true;
    redirectNotice.value = push.notice || `正在穿越云层前往 S${push.target_server_id}...`;
    const slg = useSlgStore();
    try {
      // 保留少许穿云过场动画质感
      await new Promise((r) => window.setTimeout(r, 450));
      slg.resetWorldState();
      await socket.connectUrl(push.target_ws_url);

      const reqBytes = C.PlayerLoginReq.encode(
        C.PlayerLoginReq.create({
          account: brief.value?.account || account.value,
          home_sector_id: brief.value?.homeSectorId || 1,
          transfer_token: push.transfer_token,
        }),
      ).finish();
      const respBytes = await socket.request(MsgId.PLAYER_LOGIN_REQ, MsgId.PLAYER_LOGIN_RESP, reqBytes);
      const resp = C.PlayerLoginResp.decode(respBytes);
      if (resp.code !== ErrorCode.ERROR_CODE_OK) {
        showToast(getErrorText(resp.code, '切服自动重连失败'));
        phase.value = 'login';
        return;
      }
      if (resp.brief) brief.value = mapBrief(resp.brief);
      currentServerId.value = Number(resp.current_server_id || push.target_server_id);
      isKvkServer.value = Boolean(resp.is_kvk_server);
      syncServerTime(Number(resp.server_time_ms || 0));

      await bootstrapWorldData();
      if (push.new_x > 0 && push.new_y > 0) {
        slg.requestFocus(push.new_x, push.new_y, 1.0);
      }
      showToast(`已成功抵达 S${currentServerId.value}${isKvkServer.value ? ' KvK 战场' : ''}！`, 4000);
    } catch (err) {
      showToast(`切服重连失败：${err instanceof Error ? err.message : String(err)}`, 5000);
      phase.value = 'login';
    } finally {
      redirecting.value = false;
      redirectNotice.value = '';
    }
  }

  async function bootstrapWorldData(): Promise<void> {
    const slg = useSlgStore();
    await Promise.allSettled([
      slg.fetchCityInfo(),
      fetchBagInfo(),
      fetchMailList(0),
      slg.fetchKvkInfo(),
      slg.fetchBookmarks(),
      brief.value && Number(brief.value.allianceId) > 0 ? fetchAllianceInfo() : Promise.resolve(),
    ]);
  }

  function logoutToLogin(): void {
    socket.disconnect('logout');
    useSlgStore().resetWorldState();
    brief.value = null;
    allianceDetail.value = null;
    phase.value = 'login';
    loginStage.value = 'sector';
    void loadSectors();
  }

  // ==================== 背包 ====================

  async function fetchBagInfo(): Promise<void> {
    const respBytes = await socket.request(MsgId.BAG_INFO_REQ, MsgId.BAG_INFO_RESP, new Uint8Array());
    const resp = C.BagInfoResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      const next: Record<number, number> = {};
      for (const st of resp.items ?? []) {
        next[Number(st.item_id ?? 0)] = Number(st.count ?? 0);
      }
      bagItems.value = next;
    }
  }

  async function useItem(itemId: number, count = 1): Promise<boolean> {
    const reqBytes = C.ItemUseReq.encode(C.ItemUseReq.create({ item_id: itemId, count })).finish();
    const respBytes = await socket.request(MsgId.ITEM_USE_REQ, MsgId.ITEM_USE_RESP, reqBytes);
    const resp = C.ItemUseResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '使用道具失败'));
      return false;
    }
    showToast('道具使用成功');
    return true;
  }

  // ==================== 独立联盟系统（12 个接口） ====================

  async function fetchAllianceList(keyword = ''): Promise<void> {
    const reqBytes = C.AllianceListReq.encode(C.AllianceListReq.create({ keyword })).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_LIST_REQ, MsgId.ALLIANCE_LIST_RESP, reqBytes);
    const resp = C.AllianceListResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      allianceList.value = (resp.alliances ?? []).map(mapAllianceBrief);
    }
  }

  async function fetchAllianceInfo(): Promise<void> {
    const respBytes = await socket.request(MsgId.ALLIANCE_INFO_REQ, MsgId.ALLIANCE_INFO_RESP, new Uint8Array());
    const resp = C.AllianceInfoResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      allianceDetail.value = mapAllianceDetail(resp.alliance);
      if (brief.value && allianceDetail.value) {
        brief.value = {
          ...brief.value,
          allianceId: allianceDetail.value.brief.allianceId,
          allianceTag: allianceDetail.value.brief.tag,
        };
      }
    }
  }

  async function createAlliance(name: string, tag: string, notice: string): Promise<boolean> {
    const reqBytes = C.AllianceCreateReq.encode(C.AllianceCreateReq.create({ name, tag, notice })).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_CREATE_REQ, MsgId.ALLIANCE_CREATE_RESP, reqBytes);
    const resp = C.AllianceCreateResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '创建联盟失败'));
      return false;
    }
    allianceDetail.value = mapAllianceDetail(resp.alliance);
    if (brief.value && allianceDetail.value) {
      brief.value = {
        ...brief.value,
        allianceId: allianceDetail.value.brief.allianceId,
        allianceTag: allianceDetail.value.brief.tag,
      };
    }
    showToast(`联盟 [${tag}] ${name} 创建成功！`);
    return true;
  }

  async function applyAlliance(allianceId: string, message = '申请加入'): Promise<boolean> {
    const reqBytes = C.AllianceApplyReq.encode(
      C.AllianceApplyReq.create({ alliance_id: Number(allianceId), message }),
    ).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_APPLY_REQ, MsgId.ALLIANCE_APPLY_RESP, reqBytes);
    const resp = C.AllianceApplyResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '入盟申请失败'));
      return false;
    }
    showToast(resp.joined_direct ? '已加入联盟！' : '已提交入盟申请，等待管理审批');
    return true;
  }

  async function approveAllianceApply(applicantPlayerId: string, approve: boolean): Promise<void> {
    const reqBytes = C.AllianceApproveReq.encode(
      C.AllianceApproveReq.create({ applicant_player_id: Number(applicantPlayerId), approve }),
    ).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_APPROVE_REQ, MsgId.ALLIANCE_APPROVE_RESP, reqBytes);
    const resp = C.AllianceApproveResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '审批失败'));
      return;
    }
    allianceDetail.value = mapAllianceDetail(resp.alliance);
    showToast(approve ? '已同意入盟' : '已拒绝申请');
  }

  async function leaveOrKickAlliance(targetPlayerId = '0'): Promise<boolean> {
    const reqBytes = C.AllianceLeaveOrKickReq.encode(
      C.AllianceLeaveOrKickReq.create({ target_player_id: Number(targetPlayerId) }),
    ).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_LEAVE_KICK_REQ, MsgId.ALLIANCE_LEAVE_KICK_RESP, reqBytes);
    const resp = C.AllianceLeaveOrKickResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '操作失败'));
      return false;
    }
    if (targetPlayerId === '0' || targetPlayerId === myPlayerId.value) {
      allianceDetail.value = null;
      showToast('已退出联盟');
    } else {
      await fetchAllianceInfo();
      showToast('已踢出成员');
    }
    return true;
  }

  async function setAllianceRank(targetPlayerId: string, rank: number, officialType = 0): Promise<void> {
    const reqBytes = C.AllianceSetRankReq.encode(
      C.AllianceSetRankReq.create({ target_player_id: Number(targetPlayerId), rank, official_type: officialType }),
    ).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_SET_RANK_REQ, MsgId.ALLIANCE_SET_RANK_RESP, reqBytes);
    const resp = C.AllianceSetRankResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '设置职级失败'));
      return;
    }
    allianceDetail.value = mapAllianceDetail(resp.alliance);
    showToast('成员职级已更新');
  }

  async function fetchAllianceHelps(): Promise<void> {
    const respBytes = await socket.request(MsgId.ALLIANCE_HELP_LIST_REQ, MsgId.ALLIANCE_HELP_LIST_RESP, new Uint8Array());
    const resp = C.AllianceHelpListResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      allianceHelps.value = (resp.items ?? []).map((it) => ({
        helpId: it.help_id || '',
        playerId: String(it.player_id ?? '0'),
        nickname: it.nickname || '',
        queueId: it.queue_id || '',
        queueType: Number(it.queue_type ?? 1),
        helpCount: Number(it.help_count ?? 0),
        maxHelpCount: Number(it.max_help_count ?? 10),
      }));
    }
  }

  async function requestAllianceHelp(queueId: string): Promise<void> {
    const reqBytes = C.AllianceHelpRequestReq.encode(C.AllianceHelpRequestReq.create({ queue_id: queueId })).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_HELP_REQUEST_REQ, MsgId.ALLIANCE_HELP_REQUEST_RESP, reqBytes);
    const resp = C.AllianceHelpRequestResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '求助失败'));
      return;
    }
    showToast('已向全盟发出队列加速求助！');
  }

  async function clickAllianceHelpAll(): Promise<void> {
    const respBytes = await socket.request(MsgId.ALLIANCE_HELP_CLICK_REQ, MsgId.ALLIANCE_HELP_CLICK_RESP, new Uint8Array());
    const resp = C.AllianceHelpClickResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '帮助失败'));
      return;
    }
    showToast(`一键帮助了 ${resp.helped_count} 个盟友队列！`);
    await fetchAllianceHelps();
  }

  async function donateAllianceTech(techId: number, resType = 1001): Promise<void> {
    const reqBytes = C.AllianceTechDonateReq.encode(
      C.AllianceTechDonateReq.create({ tech_id: techId, res_type: resType }),
    ).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_TECH_DONATE_REQ, MsgId.ALLIANCE_TECH_DONATE_RESP, reqBytes);
    const resp = C.AllianceTechDonateResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '捐献失败'));
      return;
    }
    showToast('联盟科技捐献成功！');
    await fetchAllianceInfo();
  }

  async function buildAllianceFlag(objType: number, x: number, y: number): Promise<boolean> {
    const reqBytes = C.AllianceFlagBuildReq.encode(
      C.AllianceFlagBuildReq.create({ obj_type: objType, x, y }),
    ).finish();
    const respBytes = await socket.request(MsgId.ALLIANCE_FLAG_BUILD_REQ, MsgId.ALLIANCE_FLAG_BUILD_RESP, reqBytes);
    const resp = C.AllianceFlagBuildResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '放置联盟建筑失败'));
      return false;
    }
    showToast(`已在 (${x}, ${y}) 放置联盟${objType === 9 ? '要塞' : '领地旗帜'}！`);
    await fetchAllianceInfo();
    return true;
  }

  // ==================== 邮件 ====================

  async function fetchMailList(category = 0): Promise<void> {
    const reqBytes = C.MailListReq.encode(C.MailListReq.create({ category })).finish();
    const respBytes = await socket.request(MsgId.MAIL_LIST_REQ, MsgId.MAIL_LIST_RESP, reqBytes);
    const resp = C.MailListResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      mails.value = (resp.mails ?? []).map(mapMailItem);
      unreadMailCount.value = Number(resp.unread_count ?? 0);
    }
  }

  async function readMail(mailId = '0'): Promise<void> {
    const reqBytes = C.MailReadReq.encode(C.MailReadReq.create({ mail_id: Number(mailId) })).finish();
    await socket.request(MsgId.MAIL_READ_REQ, MsgId.MAIL_READ_RESP, reqBytes);
    await fetchMailList(0);
  }

  async function claimMail(mailId = '0'): Promise<void> {
    const reqBytes = C.MailClaimReq.encode(C.MailClaimReq.create({ mail_id: Number(mailId) })).finish();
    const respBytes = await socket.request(MsgId.MAIL_CLAIM_REQ, MsgId.MAIL_CLAIM_RESP, reqBytes);
    const resp = C.MailClaimResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '领取失败'));
      return;
    }
    showToast(`已领取 ${resp.claimed_items?.length ?? 0} 项邮件附件！`);
    await fetchMailList(0);
  }

  async function deleteMail(mailId = '0'): Promise<void> {
    const reqBytes = C.MailDeleteReq.encode(C.MailDeleteReq.create({ mail_id: Number(mailId) })).finish();
    await socket.request(MsgId.MAIL_DELETE_REQ, MsgId.MAIL_DELETE_RESP, reqBytes);
    await fetchMailList(0);
  }

  // ==================== 排行榜 ====================

  async function fetchRankList(rankType: number, topN = 50): Promise<void> {
    currentRankType.value = rankType;
    const reqBytes = C.RankListReq.encode(C.RankListReq.create({ rank_type: rankType, top_n: topN })).finish();
    const respBytes = await socket.request(MsgId.RANK_LIST_REQ, MsgId.RANK_LIST_RESP, reqBytes);
    const resp = C.RankListResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      rankEntries.value = (resp.entries ?? []).map((e) => ({
        rank: Number(e.rank ?? 0),
        entityId: String(e.entity_id ?? '0'),
        name: e.name || '',
        tag: e.tag || '',
        sectorId: Number(e.sector_id ?? 0),
        score: Number(e.score ?? 0),
        updatedAt: Number(e.updated_at ?? 0),
      }));
      myRankEntry.value = resp.my_entry
        ? {
            rank: Number(resp.my_entry.rank ?? 0),
            entityId: String(resp.my_entry.entity_id ?? '0'),
            name: resp.my_entry.name || '',
            tag: resp.my_entry.tag || '',
            sectorId: Number(resp.my_entry.sector_id ?? 0),
            score: Number(resp.my_entry.score ?? 0),
            updatedAt: Number(resp.my_entry.updated_at ?? 0),
          }
        : null;
    }
  }

  // ==================== 聊天 ====================

  async function fetchChatHistory(channel: number): Promise<void> {
    const reqBytes = C.ChatHistoryReq.encode(C.ChatHistoryReq.create({ channel })).finish();
    const respBytes = await socket.request(MsgId.CHAT_HISTORY_REQ, MsgId.CHAT_HISTORY_RESP, reqBytes);
    const resp = C.ChatHistoryResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      chatMessages.value = {
        ...chatMessages.value,
        [channel]: (resp.messages ?? []).map(mapChatMsg),
      };
    }
  }

  async function sendChat(channel: number, content: string): Promise<boolean> {
    const trimmed = content.trim();
    if (!trimmed) return false;
    const reqBytes = C.ChatSendReq.encode(C.ChatSendReq.create({ channel, content: trimmed })).finish();
    const respBytes = await socket.request(MsgId.CHAT_SEND_REQ, MsgId.CHAT_SEND_RESP, reqBytes);
    const resp = C.ChatSendResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      showToast(getErrorText(resp.code, '发送失败'));
      return false;
    }
    return true;
  }

  // ==================== GM 调试面板 ====================

  async function runGmClockAdvance(deltaSec: number, reset = false): Promise<void> {
    try {
      const res = await gmClockAdvance(reset ? { reset: true } : { deltaSec });
      syncServerTime(res.serverTimeMs);
      showToast(reset ? '集群逻辑时钟已归零' : `集群逻辑时钟已快进 +${deltaSec} 秒`);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
    }
  }

  async function runGmKvkAdvance(targetPhase?: number): Promise<void> {
    try {
      const res = await gmKvkAdvance(targetPhase);
      showToast(`KvK 阶段切换成功：Phase ${res.phase} (${res.message || 'OK'})`);
      await useSlgStore().fetchKvkInfo();
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
    }
  }

  async function runGmGrantSelf(): Promise<void> {
    try {
      const res = await gmPlayerGrant({
        serverId: currentServerId.value,
        playerId: Number(myPlayerId.value || 0),
        account: brief.value?.account || account.value,
      });
      showToast(`GM 礼包已发放到 S${res.serverId}：${res.message}`);
      await Promise.allSettled([fetchBagInfo(), useSlgStore().fetchCityInfo()]);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
    }
  }

  async function refreshClusterStatus(): Promise<void> {
    try {
      clusterStatus.value = await fetchClusterStatus();
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err));
    }
  }

  return {
    socket,
    phase,
    loginStage,
    account,
    nickname,
    sectors,
    sectorsLoaded,
    clusterReady,
    loading,
    brief,
    currentServerId,
    isKvkServer,
    serverTimeOffsetMs,
    redirecting,
    redirectNotice,
    toastMessage,
    bagItems,
    allianceList,
    allianceDetail,
    allianceHelps,
    mails,
    unreadMailCount,
    rankEntries,
    myRankEntry,
    currentRankType,
    chatMessages,
    marqueeText,
    clusterStatus,
    myPlayerId,
    myAllianceId,
    showToast,
    syncServerTime,
    logicalNowMs,
    loginAccount,
    switchAccount,
    loadSectors,
    enterSector,
    logoutToLogin,
    fetchBagInfo,
    useItem,
    fetchAllianceList,
    fetchAllianceInfo,
    createAlliance,
    applyAlliance,
    approveAllianceApply,
    leaveOrKickAlliance,
    setAllianceRank,
    fetchAllianceHelps,
    requestAllianceHelp,
    clickAllianceHelpAll,
    donateAllianceTech,
    buildAllianceFlag,
    fetchMailList,
    readMail,
    claimMail,
    deleteMail,
    fetchRankList,
    fetchChatHistory,
    sendChat,
    runGmClockAdvance,
    runGmKvkAdvance,
    runGmGrantSelf,
    refreshClusterStatus,
  };
});
