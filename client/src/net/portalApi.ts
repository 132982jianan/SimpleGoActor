export interface SectorRouteItem {
  sectorId: number;
  name: string;
  status: number;
  allowMigrateIn: boolean;
  registeredCount: number;
  healthy: boolean;
  hasRole: boolean;
  playerId?: string;
  nickname?: string;
  castleLevel?: number;
  power?: number;
  currentServerId: number;
  inKvk: boolean;
  connectWsUrl: string;
}

export interface AccountLoginResponse {
  ok: boolean;
  account: string;
  serverTimeMs: number;
  clusterReady: boolean;
}

export interface SectorsResponse {
  account: string;
  serverTimeMs: number;
  clusterReady: boolean;
  sectors: SectorRouteItem[];
}

export interface ClusterStatusResponse {
  serverTimeMs: number;
  offsetMs: number;
  games: Array<{
    nodeId: number;
    serverId: number;
    serverMode: string;
    wsUrl: string;
    rpcAddr: string;
    healthy: boolean;
    onlinePlayers?: number;
    mapObjCount?: number;
    activeTroops?: number;
    activeBattles?: number;
    activeRallies?: number;
    serverTimeMs?: number;
  }>;
  alliances: Array<Record<string, unknown>>;
  centers: Array<Record<string, unknown>>;
  kvk?: {
    seasonId: number;
    seasonName: string;
    phase: number;
    phaseEndTimeMs: number;
    kvkServerId: number;
  };
}

/**
 * 独立账号登录协议：POST /api/account/login 确认登录账号，成功后再由单独的 /api/sectors 协议请求服务器列表与角色信息
 */
export async function portalAccountLogin(account: string): Promise<AccountLoginResponse> {
  const resp = await fetch('/api/account/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ account: account.trim() }),
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `账号登录失败（HTTP ${resp.status}）`);
  }
  return data as AccountLoginResponse;
}

/**
 * 独立服务器列表协议：GET /api/sectors?account=xxx 获取区服列表、当前账号在各服角色摘要与直连 WS 地址
 */
export async function fetchSectors(account: string): Promise<SectorsResponse> {
  const q = encodeURIComponent(account.trim());
  const resp = await fetch(`/api/sectors?account=${q}`, {
    method: 'GET',
    headers: { Accept: 'application/json' },
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `获取区服列表失败（HTTP ${resp.status}）`);
  }
  return data as SectorsResponse;
}

/**
 * GM：全集群逻辑时钟快进或重置
 */
export async function gmClockAdvance(params: { deltaSec?: number; deltaMs?: number; reset?: boolean }) {
  const resp = await fetch('/api/gm/clock/advance', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(params),
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `时钟快进失败（HTTP ${resp.status}）`);
  }
  return data as { ok: boolean; offsetMs: number; serverTimeMs: number };
}

/**
 * GM：一键推进 KvK 赛程阶段（targetPhase 省略或 -1 表示推进到下一阶段）
 */
export async function gmKvkAdvance(targetPhase?: number) {
  const resp = await fetch('/api/gm/kvk/advance', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(targetPhase === undefined ? {} : { targetPhase }),
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `推进 KvK 阶段失败（HTTP ${resp.status}）`);
  }
  return data as { ok: boolean; phase: number; phaseEndTimeMs: number; message: string };
}

/**
 * GM：给玩家发放快捷礼包（资源/加速卡/移民令/跨服令/兵力/体力）
 */
export async function gmPlayerGrant(params: {
  serverId?: number;
  playerId?: number;
  account?: string;
  items?: Record<number, number>;
  troops?: Record<number, number>;
  addStamina?: number;
}) {
  const resp = await fetch('/api/gm/player/grant', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(params),
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `GM 发奖失败（HTTP ${resp.status}）`);
  }
  return data as { ok: boolean; serverId: number; message: string };
}

export interface PublicBulletinItem {
  bulletinId: number;
  type: number;
  title: string;
  content: string;
  weight: number;
  beginTime: number;
  endTime: number;
  duration: number;
  position: number[];
}

export interface PublicBulletinsResponse {
  serverTimeMs: number;
  items: PublicBulletinItem[];
}

/**
 * 公开公告协议：GET /api/bulletins 拉取当前生效中的登录公告或滚屏公告
 */
export async function fetchBulletins(type?: number, sectorId?: number): Promise<PublicBulletinsResponse> {
  const params = new URLSearchParams();
  if (type && type > 0) params.set('type', String(type));
  if (sectorId && sectorId > 0) params.set('sectorId', String(sectorId));
  const query = params.toString();
  const resp = await fetch(`/api/bulletins${query ? `?${query}` : ''}`, {
    method: 'GET',
    headers: { Accept: 'application/json' },
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `获取公告失败（HTTP ${resp.status}）`);
  }
  return data as PublicBulletinsResponse;
}

/**
 * GM：查询 8 容器集群健康与实时大地图负载
 */
export async function fetchClusterStatus(): Promise<ClusterStatusResponse> {
  const resp = await fetch('/api/gm/cluster/status', {
    method: 'GET',
    headers: { Accept: 'application/json' },
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `获取集群状态失败（HTTP ${resp.status}）`);
  }
  return data as ClusterStatusResponse;
}
