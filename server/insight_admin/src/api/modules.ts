import { downloadBlob, requestApi, uploadFormData } from './http'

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

export interface MailAttachmentItem {
  itemId: number
  count: number
}

export interface MailItemOption {
  itemId: number
  name: string
  quality: number
}

export interface MailTaskItem {
  taskId: number
  title: string
  content: string
  sendReason: string
  scope: 'roles' | 'sectors' | 'all'
  sectorIds: number[]
  playerIds: number[]
  onlyOnline: boolean
  minCastleLevel: number
  maxCastleLevel: number
  attachments: MailAttachmentItem[]
  validityDays: number
  plannedAt: number
  status: 'pending' | 'sending' | 'sent' | 'failed' | 'deleted'
  targetCount: number
  successCount: number
  failCount: number
  errorMessage: string
  operator: string
  sentAt: number
  createdAt: number
  updatedAt: number
}

export interface MailTaskPage {
  total: number
  page: number
  pageSize: number
  items: MailTaskItem[]
}

export interface SaveMailTaskPayload {
  title: string
  content: string
  sendReason: string
  scope: 'roles' | 'sectors' | 'all'
  sectorIds: number[]
  playerIds: number[]
  onlyOnline: boolean
  minCastleLevel: number
  maxCastleLevel: number
  attachments: MailAttachmentItem[]
  validityDays: number
  plannedAt: number
  sendNow: boolean
}

export const mailApi = {
  listItems: () => requestApi<MailItemOption[]>('/api/admin/mail/items'),
  listTasks: (query: { status?: string; keyword?: string; page?: number; pageSize?: number }) =>
    requestApi<MailTaskPage>('/api/admin/mail/tasks', { query }),
  createTask: (payload: SaveMailTaskPayload) =>
    requestApi<MailTaskItem>('/api/admin/mail/tasks', { method: 'POST', body: payload }),
  updateTask: (taskId: number, payload: SaveMailTaskPayload) =>
    requestApi<MailTaskItem>(`/api/admin/mail/tasks/${taskId}`, { method: 'PUT', body: payload }),
  dispatchNow: (taskId: number) =>
    requestApi<MailTaskItem>(`/api/admin/mail/tasks/${taskId}/dispatch`, { method: 'POST' }),
  deleteTask: (taskId: number) =>
    requestApi<null>(`/api/admin/mail/tasks/${taskId}`, { method: 'DELETE' })
}

export interface BulletinItem {
  bulletinId: number
  type: 1 | 2
  title: string
  content: string
  weight: number
  sectorIds: number[]
  beginTime: number
  endTime: number
  duration: number
  position: number[]
  offline: boolean
  status: 'pending' | 'active' | 'offline'
  lastOperator: string
  createdAt: number
  updatedAt: number
}

export interface BulletinPage {
  total: number
  page: number
  pageSize: number
  items: BulletinItem[]
}

export interface SaveBulletinPayload {
  type: 1 | 2
  title: string
  content: string
  weight: number
  sectorIds: number[]
  beginTime: number
  endTime: number
  duration: number
  position: number[]
}

export const bulletinApi = {
  list: (query: { type?: number; status?: string; keyword?: string; page?: number; pageSize?: number }) =>
    requestApi<BulletinPage>('/api/admin/bulletins', { query }),
  create: (payload: SaveBulletinPayload) =>
    requestApi<BulletinItem>('/api/admin/bulletins', { method: 'POST', body: payload }),
  update: (bulletinId: number, payload: SaveBulletinPayload) =>
    requestApi<BulletinItem>(`/api/admin/bulletins/${bulletinId}`, { method: 'PUT', body: payload }),
  offline: (bulletinId: number) =>
    requestApi<BulletinItem>(`/api/admin/bulletins/${bulletinId}/offline`, { method: 'POST' }),
  broadcast: (bulletinId: number) =>
    requestApi<{ bulletinId: number; targetServers: number }>(`/api/admin/bulletins/${bulletinId}/broadcast`, { method: 'POST' }),
  remove: (bulletinId: number) =>
    requestApi<null>(`/api/admin/bulletins/${bulletinId}`, { method: 'DELETE' })
}

export interface BlockItem {
  blockId: number
  targetType: 'account' | 'role' | 'ip'
  targetValue: string
  account: string
  playerId: number
  nickname: string
  serverId: number
  blockType: 'login' | 'chat'
  startTime: number
  endTime: number
  permanent: boolean
  active: boolean
  reason: string
  operator: string
  removed: boolean
  removedBy: string
  removedAt: number
  removeReason: string
  createdAt: number
}

export interface BlockPage {
  total: number
  page: number
  pageSize: number
  items: BlockItem[]
}

export interface WhitelistRoleBrief {
  playerId: number
  nickname: string
  homeSectorId: number
  currentServerId: number
  castleLevel: number
}

export interface WhitelistItem {
  whitelistId: number
  targetType: 'account' | 'ip'
  targetValue: string
  remark: string
  enabled: boolean
  effective: boolean
  expireAt: number
  operator: string
  roles: WhitelistRoleBrief[]
  createdAt: number
  updatedAt: number
}

export interface WhitelistPage {
  total: number
  page: number
  pageSize: number
  items: WhitelistItem[]
}

export interface WhitelistResolveResult {
  account: string
  roles: WhitelistRoleBrief[]
}

export const blockApi = {
  listActive: (query: { targetType?: string; blockType?: string; keyword?: string; page?: number; pageSize?: number }) =>
    requestApi<BlockPage>('/api/admin/blocks', { query }),
  listLogs: (query: { targetType?: string; blockType?: string; keyword?: string; page?: number; pageSize?: number }) =>
    requestApi<BlockPage>('/api/admin/blocks/logs', { query }),
  create: (payload: {
    targetType: 'account' | 'role' | 'ip'
    targetValue: string
    blockType: 'login' | 'chat'
    durationMinute: number
    reason: string
  }) => requestApi<BlockItem>('/api/admin/blocks', { method: 'POST', body: payload }),
  remove: (blockId: number, reason: string) =>
    requestApi<BlockItem>(`/api/admin/blocks/${blockId}/remove`, { method: 'POST', body: { reason } })
}

export const whitelistApi = {
  list: (query: { targetType?: string; keyword?: string; onlyEffective?: boolean; page?: number; pageSize?: number }) =>
    requestApi<WhitelistPage>('/api/admin/whitelist', { query }),
  resolve: (mode: 'account' | 'role', value: string) =>
    requestApi<WhitelistResolveResult>('/api/admin/whitelist/resolve', { query: { mode, value } }),
  create: (payload: {
    targetType: 'account' | 'ip'
    targetValue: string
    remark: string
    enabled: boolean
    expireAt: number
  }) => requestApi<WhitelistItem>('/api/admin/whitelist', { method: 'POST', body: payload }),
  update: (whitelistId: number, payload: { remark: string; enabled: boolean; expireAt: number }) =>
    requestApi<WhitelistItem>(`/api/admin/whitelist/${whitelistId}`, { method: 'PUT', body: payload }),
  remove: (whitelistId: number) =>
    requestApi<null>(`/api/admin/whitelist/${whitelistId}`, { method: 'DELETE' })
}

export interface CfgNamespaceItem {
  id: string
  name: string
  description: string
  builtIn: boolean
  configCount: number
  templateCount: number
  createdBy: string
  createdAt: number
  updatedAt: number
}

export interface CfgItemSummary {
  namespace: string
  group: string
  dataId: string
  format: string
  description: string
  tags: string[]
  contentMd5: string
  version: number
  etcdModRevision: number
  hotReloadable: boolean
  requireSuperAdmin: boolean
  isDefaultTemplate: boolean
  hasActiveConfig: boolean
  syncSource: 'managed' | 'template' | 'external'
  updatedBy: string
  updatedAt: number
}

export interface CfgItemDetail {
  namespace: string
  group: string
  dataId: string
  format: string
  content: string
  description: string
  tags: string[]
  contentMd5: string
  version: number
  etcdModRevision: number
  hotReloadable: boolean
  requireSuperAdmin: boolean
  isDefaultTemplate: boolean
  syncSource: 'managed' | 'template' | 'external'
  schemaKnown: boolean
  schemaDescription: string
  updatedBy: string
  updatedAt: number
}

export interface ValidateCfgResponse {
  valid: boolean
  schemaKnown: boolean
  hotReloadable: boolean
  requireSuperAdmin: boolean
  schemaDescription: string
  errorMessage: string
}

export interface PublishCfgPayload {
  namespace: string
  group: string
  dataId: string
  format?: string
  content: string
  description?: string
  tags?: string[]
  remark?: string
  expectedVersion?: number
  expectedMd5?: string
  validateSchema?: boolean
}

export interface PromoteDefaultPayload {
  namespace: string
  group: string
  templateDataId: string
  targetGroup?: string
  content?: string
  description?: string
  tags?: string[]
  remark?: string
}

export interface CfgHistoryItem {
  id: number
  namespace: string
  group: string
  dataId: string
  version: number
  opType: string
  content: string
  prevContent: string
  contentMd5: string
  etcdModRevision: number
  remark: string
  operator: string
  remoteIp: string
  createdAt: number
}

export interface CfgHistoryPage {
  total: number
  page: number
  pageSize: number
  items: CfgHistoryItem[]
}

export interface CfgListenerNodeItem {
  nodeKind: string
  nodeId: number
  serverId: number
  processName: string
  namespace: string
  activeGroup: string
  overrideGroup: string
  source: string
  activeMd5: string
  modRevision: number
  hotReloadable: boolean
  lastReloadMs: number
  lastError: string
  syncStatus: 'SYNCED' | 'OVERRIDDEN' | 'OUT_OF_SYNC' | 'LOCAL_FALLBACK' | 'ERROR' | 'UNREACHABLE'
}

export interface CfgListenerResponse {
  namespace: string
  group: string
  dataId: string
  etcdExists: boolean
  etcdMd5: string
  etcdModRevision: number
  hotReloadable: boolean
  totalNodes: number
  syncedNodes: number
  nodes: CfgListenerNodeItem[]
}

export interface ImportCfgDetailItem {
  group: string
  dataId: string
  status: 'imported' | 'skipped' | 'failed'
  message: string
}

export interface ImportCfgResult {
  policy: string
  total: number
  imported: number
  skipped: number
  failed: number
  details: ImportCfgDetailItem[]
}

export const configCenterApi = {
  listNamespaces: () => requestApi<CfgNamespaceItem[]>('/api/admin/config/namespaces'),
  createNamespace: (payload: { id: string; name: string; description: string }) =>
    requestApi<CfgNamespaceItem>('/api/admin/config/namespaces', { method: 'POST', body: payload }),
  updateNamespace: (id: string, payload: { name: string; description: string }) =>
    requestApi<CfgNamespaceItem>(`/api/admin/config/namespaces/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: payload
    }),
  deleteNamespace: (id: string) =>
    requestApi<null>(`/api/admin/config/namespaces/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  listItems: (query: {
    namespace: string
    group?: string
    keyword?: string
    tag?: string
    includeDefault?: boolean
  }) => requestApi<CfgItemSummary[]>('/api/admin/config/items', { query }),
  getItem: (namespace: string, group: string, dataId: string) =>
    requestApi<CfgItemDetail>('/api/admin/config/item', { query: { namespace, group, dataId } }),
  validate: (payload: { dataId: string; content: string; validateSchema: boolean }) =>
    requestApi<ValidateCfgResponse>('/api/admin/config/validate', { method: 'POST', body: payload }),
  publish: (payload: PublishCfgPayload) =>
    requestApi<CfgItemDetail>('/api/admin/config/publish', { method: 'POST', body: payload }),
  promoteDefault: (payload: PromoteDefaultPayload) =>
    requestApi<CfgItemDetail>('/api/admin/config/promote-default', { method: 'POST', body: payload }),
  deleteItem: (payload: { namespace: string; group: string; dataId: string; remark?: string }) =>
    requestApi<null>('/api/admin/config/item', { method: 'DELETE', body: payload }),
  listHistory: (query: {
    namespace: string
    group?: string
    dataId?: string
    page?: number
    pageSize?: number
  }) => requestApi<CfgHistoryPage>('/api/admin/config/history', { query }),
  getHistoryDetail: (historyId: number) =>
    requestApi<CfgHistoryItem>(`/api/admin/config/history/${historyId}`),
  rollback: (payload: { historyId: number; remark?: string }) =>
    requestApi<CfgItemDetail>('/api/admin/config/rollback', { method: 'POST', body: payload }),
  getListeners: (namespace: string, group: string, dataId: string) =>
    requestApi<CfgListenerResponse>('/api/admin/config/listeners', {
      query: { namespace, group, dataId }
    }),
  exportZip: (query: { namespace: string; group?: string; dataIds?: string }) =>
    downloadBlob('/api/admin/config/export', query, `config-${query.namespace}.zip`),
  importFile: (formData: FormData) => uploadFormData<ImportCfgResult>('/api/admin/config/import', formData),
  clone: (payload: {
    sourceNamespace: string
    targetNamespace: string
    policy: 'abort' | 'skip' | 'overwrite'
    items: Array<{ group: string; dataId: string; targetGroup?: string }>
  }) => requestApi<ImportCfgResult>('/api/admin/config/clone', { method: 'POST', body: payload })
}
