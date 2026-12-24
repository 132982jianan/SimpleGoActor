import { requestApi } from './http'

export interface GmUserView {
  username: string
  role: 'super_admin' | 'operator' | 'viewer'
  usedBy: string
  mustChangePassword: boolean
  disabled: boolean
  createdAt: number
  lastLoginAt: number
}

export interface LoginResponse {
  token: string
  expiresAt: number
  user: GmUserView
}

export interface AuditLogItem {
  LogID: number
  Operator: string
  Module: string
  Action: string
  Target: string
  RequestSummary: string
  Success: boolean
  Message: string
  RemoteIP: string
  CreatedAt: number
}

export interface AuditLogPage {
  total: number
  page: number
  pageSize: number
  items: AuditLogItem[]
}

export interface EtcdStatus {
  endpoint: string
  defaultEndpoint: string
  usingDefault: boolean
  version: string
  memberName: string
  dbSizeBytes: number
  dbSizeHuman: string
  keyCount: number
}

export interface EtcdNodeItem {
  key: string
  createRevision: number
  modRevision: number
  version: number
  lease: number
}

export interface EtcdTreeNode {
  key: string
  label: string
  isDir: boolean
  hasValue: boolean
  createRevision: number
  modRevision: number
  lease: number
  children: EtcdTreeNode[]
}

export interface EtcdTreeResponse {
  endpoint: string
  prefix: string
  mode: 'tree' | 'list'
  total: number
  tree?: EtcdTreeNode[]
  items: EtcdNodeItem[]
}

export interface EtcdKeyDetail {
  endpoint: string
  key: string
  value: string
  createRevision: number
  modRevision: number
  version: number
  lease: number
  ttl: number
  isDangerPath: boolean
}

export interface NodeRuntimeItem {
  kind: string
  nodeId: number
  routingId: number
  serverMode: string
  processName: string
  rpcAddr: string
  publicAddr: string
  healthy: boolean
  uptimeMs: number
  allocMB: number
  sysMB: number
  goroutines: number
  totalActors: number
  totalMailboxDepth: number
  onlinePlayers: number
  mapObjCount: number
  activeTroops: number
  activeBattles: number
  activeRallies: number
}

export interface ActorGroupStatItem {
  actorType: string
  activeCount: number
  mailboxDepth: number
  processedCount: number
  avgCostMs: number
  maxCostMs: number
}

export interface NodeActorsResponse {
  kind: string
  routingId: number
  uptimeMs: number
  allocMB: number
  goroutines: number
  totalActors: number
  totalMailboxDepth: number
  actorGroups: ActorGroupStatItem[]
}

export interface ClockStatus {
  physicalTimeMs: number
  serverTimeMs: number
  offsetMs: number
}

export interface KvkStatus {
  seasonId: number
  seasonName: string
  phase: number
  phaseEndTimeMs: number
  kvkServerId: number
  message?: string
}

export interface AllianceRoutingResponse {
  routing: {
    shardCount: number
    replaceSpec: string
    slot2Node: Record<string, number>
  }
  onlineNodes: Array<{
    kind: string
    nodeId: number
    serverId: number
    privateIp: string
    privateRpcPort: number
    processName: string
  }>
}

export interface PlayerSummaryItem {
  playerId: number
  account: string
  nickname: string
  homeSectorId: number
  currentServerId: number
  inCrossServer: number
  online: boolean
  castleLevel: number
  power: number
  allianceId: number
  allianceTag: string
  cityX: number
  cityY: number
  stamina: number
  updatedAt: number
  items?: Record<string, number>
  idleTroops?: Record<string, number>
}

export interface SectorAdminItem {
  sectorId: number
  name: string
  status: number
  allowMigrateIn: boolean
  openAtMillis: number
  registeredCount: number
  onlinePlayers: number
  nodeHealthy: boolean
  wsUrl: string
}

export const authApi = {
  login: (username: string, password: string) =>
    requestApi<LoginResponse>('/api/admin/auth/login', {
      method: 'POST',
      body: { username, password },
      skipAuthRedirect: true
    }),
  logout: () => requestApi<null>('/api/admin/auth/logout', { method: 'POST' }),
  me: () => requestApi<GmUserView>('/api/admin/auth/me'),
  changePassword: (oldPassword: string, newPassword: string) =>
    requestApi<null>('/api/admin/auth/change-password', {
      method: 'POST',
      body: { oldPassword, newPassword }
    }),
  listUsers: () => requestApi<GmUserView[]>('/api/admin/users'),
  createUser: (payload: { username: string; password: string; role: string; usedBy: string }) =>
    requestApi<GmUserView>('/api/admin/users', { method: 'POST', body: payload }),
  resetPassword: (username: string, newPassword: string) =>
    requestApi<null>('/api/admin/users/reset-password', {
      method: 'POST',
      body: { username, newPassword }
    }),
  deleteUser: (username: string) =>
    requestApi<null>(`/api/admin/users/${encodeURIComponent(username)}`, { method: 'DELETE' }),
  queryAuditLogs: (query: {
    operator?: string
    module?: string
    action?: string
    keyword?: string
    page?: number
    pageSize?: number
  }) => requestApi<AuditLogPage>('/api/admin/audit/logs', { query })
}

export const etcdApi = {
  getStatus: (endpoint?: string) =>
    requestApi<EtcdStatus>('/api/admin/etcd/status', { query: { endpoint } }),
  getTree: (params: { endpoint?: string; prefix?: string; mode?: 'tree' | 'list'; keyword?: string }) =>
    requestApi<EtcdTreeResponse>('/api/admin/etcd/tree', { query: params }),
  getKey: (key: string, endpoint?: string) =>
    requestApi<EtcdKeyDetail>('/api/admin/etcd/key', { query: { key, endpoint } }),
  putKey: (payload: { endpoint?: string; key: string; value: string; ttl?: number; confirmDanger?: boolean }) =>
    requestApi<EtcdKeyDetail>('/api/admin/etcd/key', { method: 'POST', body: payload }),
  deleteKey: (payload: { endpoint?: string; key: string; isPrefix?: boolean; confirmDanger?: boolean }) =>
    requestApi<{ deleted: number }>('/api/admin/etcd/key', { method: 'DELETE', body: payload })
}

export const nodeApi = {
  listNodes: () => requestApi<NodeRuntimeItem[]>('/api/admin/nodes'),
  getNodeActors: (kind: string, routingId: number) =>
    requestApi<NodeActorsResponse>(`/api/admin/nodes/${encodeURIComponent(kind)}/${routingId}/actors`)
}

export const opsApi = {
  getClock: () => requestApi<ClockStatus>('/api/admin/clock'),
  advanceClock: (payload: { deltaSec?: number; deltaMs?: number; reset?: boolean }) =>
    requestApi<ClockStatus>('/api/admin/clock/advance', { method: 'POST', body: payload }),
  getKvk: () => requestApi<KvkStatus>('/api/admin/kvk'),
  advanceKvk: (targetPhase?: number) =>
    requestApi<KvkStatus>('/api/admin/kvk/advance', {
      method: 'POST',
      body: targetPhase !== undefined ? { targetPhase } : {}
    }),
  getAllianceRouting: () => requestApi<AllianceRoutingResponse>('/api/admin/alliance/routing'),
  updateAllianceReplace: (replaceSpec: string) =>
    requestApi<AllianceRoutingResponse>('/api/admin/alliance/replace', {
      method: 'POST',
      body: { replaceSpec }
    })
}

export const playerApi = {
  search: (query: { account?: string; playerId?: number; serverId?: number }) =>
    requestApi<PlayerSummaryItem[]>('/api/admin/players', { query }),
  grant: (payload: {
    account?: string
    playerId?: number
    serverId?: number
    items?: Record<number, number>
    troops?: Record<number, number>
    addStamina?: number
  }) => requestApi<{ ok: boolean; serverId: number; message: string }>('/api/admin/players/grant', { method: 'POST', body: payload })
}

export const sectorApi = {
  list: () => requestApi<SectorAdminItem[]>('/api/admin/sectors'),
  updateStatus: (serverId: number, payload: { name?: string; status?: number; allowMigrateIn?: boolean }) =>
    requestApi<SectorAdminItem>(`/api/admin/sectors/${serverId}/status`, { method: 'PUT', body: payload })
}
