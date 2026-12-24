# 03. Go 版 Insight 运维后台与 Etcd 可视化管理架构设计

> **文档编号**：`03`  
> **目标路径**：`E:\03_my_github\SimpleGoActor\biz\03_Go版Insight运维后台与Etcd可视化管理架构设计.md`  
> **当前状态**：**架构设计待审核（尚未进入编码实现）**  
> **设计依据**：
> - 参考 `E:\work\server\code\insight` 与 `E:\work\server\code\insight_admin` 的运维后台架构模式（独立 `insight` 节点、Bearer JWT + 数据库会话双重鉴权、操作审计、后台单进程直挂前端静态资源免 Nginx 反代）；
> - 完整整合原 `E:\03_my_github\SimpleGoActor\etcdkeeper` 的 etcd v3 可视化读写能力，彻底摒弃 jQuery / EasyUI / Vue 2 老旧栈，采用现代 **Vue 3 + Vite + TypeScript + Element Plus + CodeMirror 6** 重构；
> - 严格遵循本仓库 [AGENTS.md](file:///E:/03_my_github/SimpleGoActor/AGENTS.md) 规范（单一二进制 `gameserver`、无 `init()` 隐式注册、单结构体单文件、`Controller -> Service -> Manager` 经 DI 装配、严格逻辑分库隔离、跨服走显式 gRPC、纯 Docker 部署）。

---

## 1. 架构访谈共识总览

经多轮设计访谈，以下 10 项核心架构决策均已达成共识并锁定：

| 序号 | 决策维度 | 已确认最终方案 |
|---|---|---|
| **Q1** | **后端架构形态** | 纳入 `server/` 单一二进制 `gameserver`，新增第 5 类节点 **`--kind=insight`**（`server/insight/`），复用现有 `common/di`、`common/etcd`、`common/rpc`、`common/mongo`，加入 `deploy/docker-compose.yml` 成为第 15 个容器随集群一键启停。 |
| **Q2** | **前端技术栈** | 根目录新建 `insight_admin/`，采用 **Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router 4**（与 `client/` 同代技术栈，零 jQuery / EasyUI / Vue 2 / Webpack）。 |
| **Q3** | **静态资源交付方式** | **外部目录挂载（对齐参考版 `AdminFrontendStaticEx.kt`）**：构建产物 `dist/` 输出并挂载到容器 `/app/admin_dist`（支持 `INSIGHT_ADMIN_DIST` 覆盖），`insight` HTTP 服务直挂静态资源与 SPA History 回退，前端更新无需重编 Go 二进制。 |
| **Q4** | **一期 / 二期功能分层** | **一期全量落地**：登录鉴权 / GM 用户 / 审计日志 + **etcd 可视化管理** + 集群节点与 Actor 监控 + 游戏时间 / KvK / 联盟热备路由 + 玩家查询与发奖 + 区服状态管理；**二期**（本文档定好 Schema 与 API 契约、前端先挂菜单与二期占位页）：系统邮件调度、登录/滚屏公告、封禁与白名单（含登录拦截）。 |
| **Q5** | **etcd 模块功能与安全边界** | 默认直连当前集群 etcd（直接复用 `EtcdService`，免输地址）+ 允许顶部临时切换外部其他 etcd 端点；统一走 GM JWT 鉴权；支持树形 / 列表双视图、前缀搜索、TTL 倒计时与 Revision 展示；每次增/改/删强制落库审计日志，对 `/simplegoactor/nodes/*`、`/simplegoactor/routing/*` 等核心路径触发二次确认弹窗。 |
| **Q6** | **etcd 值编辑器选型** | 采用轻量级 **CodeMirror 6**（支持 JSON 语法高亮、代码折叠、语法校验、一键格式化与搜索），替代原 `etcdkeeper` 的 Ace Editor，打包体积小且与 Vue 3 无缝集成。 |
| **Q7** | **MongoDB 分库与跨服边界** | 升级为**四层严格逻辑分库**：新增第 4 逻辑库 **`simplegoactor_insight`** 独占存储 GM 账号、会话、审计日志及二期运维表；`insight` 仅额外授权访问 `simplegoactor_global` 元数据，**严禁直连/直写各 `simplegoactor_s<id>` 单服库或 `simplegoactor_alliance` 库**，跨服玩家查询/发奖/时钟/KvK 一律经 gRPC 走目标服 Actor 串行执行。 |
| **Q8** | **旧接口与旧目录收敛** | 全部运营管理接口收口至 `insight`（`/api/admin/*` 统一 JWT 鉴权 + 审计）；`portal` 原 `/api/gm/*` 过渡期保留作为本地无鉴权调试快捷入口；`insight` 落地验收通过后**彻底删除根目录 `etcdkeeper/` 目录**。 |
| **Q9** | **端口与前端构建流水线** | 延续 `+10000` 宿主机偏移规则，分配 `insight` 容器 **HTTP `20500` → 宿主机 `30500`**、**RPC `21500` → 宿主机 `31500`**；`deploy/start.bat` 自动检测 `insight_admin/dist`（缺失时自动调用宿主机 `npm` 或 Docker `node:22-alpine` 构建并同步至 `deploy/data/insight/admin_dist`），并配套独立前端重编脚本 `insight_admin/build.bat`。 |
| **Q10** | **初始化安全与配套修复** | 启动时自动引导默认超管 `admin`（密码读取 `INSIGHT_ADMIN_INIT_PASSWORD`，本地默认 `admin123`，首次登录前端提示改密）；同步将 `common/rpc/node_subscriber.go` 中 `alliance routing replace spec synced` 每 5 秒无变更刷屏日志问题一并修复。 |

---

## 2. 总体架构、5 类节点拓扑与 15 容器端口规划

### 2.1 集群全景拓扑

```mermaid
flowchart TB
    Browser["运维浏览器 (http://127.0.0.1:30500)"]

    subgraph InsightNode["insight (15号容器 HTTP 30500 / RPC 31500)"]
        Static["SPA 静态托管 (/app/admin_dist)"]
        AuthMW["JWT + DB Session 双重鉴权 & 审计中间件"]
        EtcdMod["Etcd 可视化管理模块"]
        OpsMod["节点监控 / 时钟 / KvK / 联盟路由 / 玩家 / 区服"]
    end

    Browser -- "静态页面 & /api/admin/*" --> InsightNode
    AuthMW --> EtcdMod
    AuthMW --> OpsMod

    EtcdMod -- "默认复用 EtcdService / 或按需切外部端点 (gRPC)" --> Etcd["etcd (2379 / 宿主机 42379)"]
    OpsMod -- "独占读写 simplegoactor_insight + 元数据读 global" --> Mongo["MongoDB (37017 / 宿主机 47017)"]
    OpsMod -- "rpc.CallCenter (时钟 / KvK / 状态)" --> Center["center (RPC 21300)"]
    OpsMod -- "rpc.CallGame (玩家摘要 / 发奖 / Actor统计)" --> Games["game1~5 + game1001 (RPC 21200~21205)"]
    OpsMod -- "rpc.CallAlliance (联盟服状态 / Actor统计)" --> Alliances["alliance1~4 (RPC 21400~21403)"]
    OpsMod -- "rpc.CallPortal (Portal 节点状态)" --> Portal["portal (HTTP 20000 / RPC 21000)"]
```

### 2.2 15 容器端口增量规划

在现有 14 容器集群基础上，仅新增 `insight` 容器（遵循 `basePort + id - 1` 与 `+10000` 宿主机偏移，零端口冲突）：

| 容器名 | 启动参数 | 容器监听端口 | 宿主机映射端口 | 授权 MongoDB 分库 | 职责说明 |
|---|---|---|---|---|---|
| `simplegoactor-insight` | `--kind=insight --id=1 --config=/app/config/default.yaml` | HTTP `20500` / RPC `21500` | HTTP `30500` / RPC `31500` | `simplegoactor_insight`（独占）+ `simplegoactor_global`（元数据） | 运维后台 API、etcd 可视化代理、SPA 静态前端托管 |

对应需扩展的配置项：
- `server/common/etcd/node_info.go`：新增 `NodeKindInsight NodeKind = "insight"`，并在 `ParseNodeKind` 中支持解析。
- `server/common/config/node_config.go`：新增 `InsightBaseHTTPPort`（默认 `20500`）与 `InsightBaseRPCPort`（默认 `21500`），扩展 `ListenHTTPPort()`、`PublicHTTPPort()`、`ListenRPCPort()` 支持 `insight`。
- `server/config/default.yaml`：补充 `insight_base_http_port: 20500`、`insight_base_rpc_port: 21500` 以及 `insight:` 配置段（`admin_dist_dir`、`jwt_secret`、`jwt_expire_hours`、`init_admin_password`）。

---

## 3. 四层严格逻辑分库与数据模型设计

### 3.1 分库权限矩阵（升级自三层分库）

严格守住“**业务单服库只能由对应 `game` 进程串行读写**”的红线，新增第 4 逻辑库 `simplegoactor_insight` 彻底隔离运维数据与游戏业务数据：

| 逻辑分库 | 授权节点 | 包含集合 | 读写边界 |
|---|---|---|---|
| `simplegoactor_insight`（**新增**） | **仅 `insight`** | `db_gm_user`、`db_gm_session`、`db_gm_operation_log`（二期新增：`db_gm_mail_task`、`db_gm_bulletin`、`db_gm_block`、`db_gm_whitelist`） | `insight` 独占读写 |
| `simplegoactor_global` | `portal` / `center` / `game` / `alliance(id_seq)` / **`insight`** | `db_sector`、`db_account`、`db_id_seq`、`db_kvk_state`、`db_mail`、`db_global_clock` | `insight` 读 `db_account/db_kvk_state/db_global_clock/db_mail`，读写 `db_sector` |
| `simplegoactor_alliance` | **仅 `alliance`** | `db_alliance*` | `insight` **禁止直连**，经 gRPC 查询 |
| `simplegoactor_s<serverId>` | **仅对应 `game`** | `db_player`、`db_slg_map_obj`、`db_slg_troop`、`db_slg_rank` | `insight` **禁止直连**，玩家查询与发奖一律经 `rpc.CallGame` 走目标 `PlayerActor` |

### 3.2 一期核心集合 Schema（`server/common/db/`）

严格遵循单结构体单文件规范：

1. **`db_gm_user.go`（集合 `db_gm_user`）**
   - `ID string`（`_id`，即用户名，唯一，超管固定为 `"admin"`）
   - `PasswordHash string`（BCrypt 哈希，严禁明文）
   - `Role string`（`"super_admin"` | `"operator"` | `"viewer"`）
   - `UsedBy string`（使用人备注）
   - `SessionVersion int64`（改密/重置密码/禁用时自增，使该账号全部历史 JWT 立即失效）
   - `MustChangePassword bool`（初始密码登录时为 `true`，改密后置 `false`）
   - `Disabled bool`（是否停用）
   - `CreatedAt int64` / `UpdatedAt int64` / `LastLoginAt int64`

2. **`db_gm_session.go`（集合 `db_gm_session`）**
   - `ID string`（`_id`，即 JWT 的 `jti`）
   - `Username string`（索引 `idx_username`）
   - `SessionVersion int64`（与 `db_gm_user.SessionVersion` 强一致校验）
   - `RemoteIP string`
   - `ExpiresAt int64`（索引 `idx_expires_at`，支持主动注销与过期清理）
   - `CreatedAt int64`

3. **`db_gm_operation_log.go`（集合 `db_gm_operation_log`）**
   - `ID int64`（`_id`，来自全局发号器 `DbIdSeq`）
   - `Operator string`（操作人用户名）
   - `Module string`（模块枚举：`auth` / `etcd` / `clock` / `kvk` / `alliance_routing` / `player` / `sector`）
   - `Action string`（动作名，如 `etcd.put`、`etcd.delete`、`clock.advance`、`player.grant`、`alliance.replace`）
   - `Target string`（操作目标，如 etcd Key 路径、玩家 ID、区服 ID）
   - `RequestSummary string`（脱敏后的请求摘要，截断上限 2KB，密码字段绝不落库）
   - `Success bool`
   - `Message string`（失败原因或结果摘要）
   - `RemoteIP string`
   - `CreatedAt int64`（复合索引 `idx_created_at`、`idx_module_created`）

### 3.3 二期预留集合 Schema（仅定义契约，二期建表落地）

- `db_gm_mail_task`：定时/全服/定向系统邮件任务单（状态机 `PENDING -> DISPATCHING -> DONE/FAILED`）
- `db_gm_bulletin`：登录公告与滚屏公告配置（生效时间窗口、目标区服、内容）
- `db_gm_block`：账号/角色封禁表（封禁类型、过期时间、原因、操作人，配合 `portal` / `game` 登录拦截）
- `db_gm_whitelist`：维护期白名单账号/IP 表（配合 `portal` 选服放行）

---

## 4. Go 后端 `server/insight` 模块架构与接口设计

### 4.1 目录结构（遵循 `AGENTS.md` 规范）

```text
server/insight/
├── insight_start.go                         # 唯一 DI 注册入口（零 init()）
└── modules/
    ├── gateway/
    │   ├── gateway_service.go               # HTTP 服务生命周期、路由挂载与优雅停服
    │   ├── admin_static_handler.go          # SPA 静态资源托管（对标 AdminFrontendStaticEx.kt）
    │   └── httputil/
    │       ├── admin_response.go            # 统一返回结构 AdminResponse{Code, Message, Data}
    │       ├── admin_middleware.go          # CORS、JWT+Session 双重鉴权、超管守卫、远端 IP 提取
    │       └── http_helper.go               # 泛型 JSON 解析与响应工具
    ├── auth/
    │   ├── auth_service.go                  # 认证与审计对外唯一服务入口
    │   ├── controller/                      # 1 控制器集中注册 /api/admin/auth/*, /users/*, /audit/*
    │   ├── manager/                         # GmAuthManager, GmAuditManager
    │   └── model/                           # 每结构体独立 1 文件（LoginRequest, AdminPrincipal 等）
    ├── etcdadmin/                           # 原 etcdkeeper 核心逻辑 Go 化重构
    │   ├── etcd_admin_service.go            # etcd 可视化管理领域服务
    │   ├── controller/
    │   │   └── etcd_admin_controller.go     # /api/admin/etcd/* 路由注册
    │   ├── manager/
    │   │   ├── etcd_admin_manager.go        # 集群连接复用、临时外部端点拨号、目录树组装、CRUD 与审计
    │   │   └── etcd_tree_builder.go         # 纯无状态扁平 KV -> 层级树组装器
    │   └── model/                           # EtcdNodeItem, EtcdTreeNode, EtcdPutRequest, EtcdDeleteRequest 等
    ├── nodestatus/
    │   ├── node_status_service.go           # 全集群节点健康、Goroutine/内存与 Actor 运行时统计聚合
    │   ├── controller/
    │   ├── manager/
    │   └── model/
    ├── ops/
    │   ├── ops_service.go                   # 游戏逻辑时钟、KvK 赛程、联盟热备路由（replace_server）管理
    │   ├── controller/
    │   ├── manager/
    │   └── model/
    ├── player/
    │   ├── player_admin_service.go          # 跨服玩家查询（global.db_account + rpc.CallGame）与发奖
    │   ├── controller/
    │   ├── manager/
    │   └── model/
    └── sector/
        ├── sector_admin_service.go          # 区服列表与状态（正常/维护/推荐）管理
        ├── controller/
        ├── manager/
        └── model/
```

### 4.2 静态资源托管与路由优先级（对标 `AdminFrontendStaticEx.kt`）

`insight` 进程对外只监听一个 HTTP 端口（容器 `20500` / 宿主机 `30500`），无需额外 Nginx：

1. **API 路由优先**：所有后端接口统一以 `/api/admin/`（及健康探针 `/health`）前缀注册到 `http.ServeMux`，精准优先匹配。
2. **静态目录解析顺序**：
   - 优先环境变量 `INSIGHT_ADMIN_DIST`；
   - 次选配置项 `insight.admin_dist_dir`（容器内默认 `/app/admin_dist`）；
   - 本地开发回退 `../insight_admin/dist`、`./admin_dist`。
3. **路径安全与缓存策略**：
   - 严格执行 `filepath.Clean` + `filepath.Rel` 校验，彻底阻止 `../` 路径穿越；
   - 带哈希的构建产物（`/assets/*`）返回 `Cache-Control: public, max-age=31536000, immutable`；
   - `index.html` 与根文件返回 `Cache-Control: no-cache, no-store, must-revalidate` 防止浏览器缓存旧入口；
   - 未命中静态文件且请求头 `Accept` 包含 `text/html`（且不以 `/api/` 开头）时，自动回退返回 `index.html`，原生支持 Vue Router `history` 模式刷新不 404；非浏览器导航返回 `404`。

### 4.3 鉴权与安全机制（对标 `GmAuthService.kt`）

- **密码安全**：使用 `golang.org/x/crypto/bcrypt` 加盐哈希；初始化超管 `admin` 读取 `INSIGHT_ADMIN_INIT_PASSWORD`（本地开发默认 `admin123`，`MustChangePassword = true`）。
- **双重校验**：每次请求携带 `Authorization: Bearer <jwt>`，中间件先验签（HS256）与过期时间，再查 `db_gm_session` 验证 `jti` 存在未注销，且核对 `db_gm_user.SessionVersion` 一致且未停用——改密/重置密码/踢下线**毫秒级全端失效**。
- **角色分级**：
  - `super_admin`：全部权限 + GM 用户管理（`admin` 账号不可删、不可停用）；
  - `operator`：日常运营写操作（etcd 读写、时钟、KvK、玩家发奖、联盟路由、区服状态）；
  - `viewer`：只读查看权限（只允许 GET 接口，所有 POST/PUT/DELETE 写操作返回 `403`）。

### 4.4 一期 REST API 契约总览

统一返回包裹格式：`{ "code": 0, "message": "ok", "data": ... }`（鉴权失败 `401`，无权限 `403`，业务校验错误返回非零 `code` 与明确 `message`）。

#### （一）认证、用户与审计（`auth`）
| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `POST /api/admin/auth/login` | 公开 | 校验用户名密码，签发 JWT 并写入 `db_gm_session` 与登录审计 |
| `POST /api/admin/auth/logout` | 已登录 | 删除当前 `db_gm_session` 记录并写登出审计 |
| `GET /api/admin/auth/me` | 已登录 | 返回当前账号信息、角色与 `mustChangePassword` 标记 |
| `POST /api/admin/auth/change-password` | 已登录 | 校验旧密、更新 BCrypt 哈希并自增 `sessionVersion` |
| `GET /api/admin/users` | `super_admin` | 查询 GM 用户列表 |
| `POST /api/admin/users` | `super_admin` | 创建 GM 用户（支持指定 `operator` / `viewer`） |
| `POST /api/admin/users/reset-password` | `super_admin` | 重置指定用户密码并吊销其旧会话 |
| `DELETE /api/admin/users/{username}` | `super_admin` | 删除指定用户（禁止删 `admin`） |
| `GET /api/admin/audit/logs` | 已登录 | 分页筛选审计日志（按操作人、模块、动作、关键字、时间范围） |

#### （二）etcd 可视化管理（`etcdadmin`，完整替代 `etcdkeeper`）
| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /api/admin/etcd/status` | 已登录 | 返回当前目标端点（默认集群 etcd 或传入 `endpoint`）的集群成员名、etcd 版本、DB 大小、总 Key 数与默认端点地址 |
| `GET /api/admin/etcd/tree` | 已登录 | 参数：`endpoint`（可选，空则复用集群 `EtcdService`）、`prefix`（默认 `/`）、`mode`（`tree` \| `list`）、`keyword`（可选过滤）；使用 `WithPrefix() + WithKeysOnly()` 高效拉取，服务端组装目录树或平铺列表 |
| `GET /api/admin/etcd/key` | 已登录 | 参数：`endpoint`（可选）、`key`；返回 `value`、`createRevision`、`modRevision`、`version`、`leaseId`、`ttl`（经 `Lease.TimeToLive` 实时查询） |
| `POST /api/admin/etcd/key` | `operator+` | Body：`{ endpoint?, key, value, ttl?, confirmDanger? }`；支持新建或修改 Key；若 `ttl > 0` 自动 `Lease.Grant` 绑定租约；若修改 `/simplegoactor/nodes/` 或 `/simplegoactor/routing/` 且未带 `confirmDanger: true` 返回二次确认提示码；强制落库 `db_gm_operation_log` |
| `DELETE /api/admin/etcd/key` | `operator+` | Body：`{ endpoint?, key, isPrefix, confirmDanger? }`；支持删单个 Key 或按前缀递归删目录；危险路径强制 `confirmDanger` 校验；强制落库 `db_gm_operation_log` |

> **相较原 `etcdkeeper` 的 4 项核心改进**：
> 1. 复用进程内 `EtcdService` 长连接（不再每次请求重复新建/关闭 gRPC 连接），仅当用户在顶部切换至其他外部端点时才按短生命周期拨号并设严格超时（5s）；
> 2. 修复原 `etcdkeeper` 的 `getInfo` 中 `log.Fatal(err)` 会导致连错地址时**直接把整个进程搞崩溃**的致命 Bug，改为优雅返回结构化错误；
> 3. 统一接入 JWT 鉴权、角色权限与操作审计；
> 4. 彻底移除过时的 etcd v2 代码与无用会话 Cookie。

#### （三）集群节点与 Actor 运行时监控（`nodestatus`）
| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /api/admin/nodes` | 已登录 | 汇总 etcd 注册的全部节点（`portal`/`center`/`alliance`/`game`/`insight`）基础元数据、gRPC 连通状态，并并发采集各节点运行指标（运行时长、内存分配 `AllocMB`、Goroutine 数、活跃 Actor 数、总邮箱积压、大地图统计） |
| `GET /api/admin/nodes/{kind}/{routingId}/actors` | 已登录 | 查询指定节点的 Actor 分组明细（`ActorType`、实例数、当前邮箱长度、累计处理消息数、平均/最大单消息耗时 ms） |

> **配套底层扩展**：
> - 在 `server/common/actor/` 增加极轻量无锁原子指标统计（在 `Actor` 消费消息前后记录 `atomic.Int64` 消息数/耗时与当前邮箱深度），零锁开销不影响 Actor 吞吐；
> - 在通用节点内部 gRPC 服务新增 `GetRuntimeStats` RPC（仅需在 `common/rpc` 统一挂载一次，所有 5 类节点自动具备监控上报能力！）。

#### （四）游戏时间、KvK 与联盟热备路由（`ops`）
| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /api/admin/clock` | 已登录 | 查询当前权威逻辑时间、物理时间与偏移量 |
| `POST /api/admin/clock/advance` | `operator+` | 快进或重置全集群分布式逻辑时钟（走 `rpc.CallCenter`）+ 写审计 |
| `GET /api/admin/kvk` | 已登录 | 查询 KvK 赛季编号、当前阶段（5 阶段状态机）、阶段截止时间与各服积分摘要 |
| `POST /api/admin/kvk/advance` | `operator+` | 推进或切换 KvK 赛程阶段（走 `rpc.CallCenter`）+ 写审计 |
| `GET /api/admin/alliance/routing` | 已登录 | 查询联盟服固定 $2^n$ 槽位（默认 4 槽位）、各槽位当前目标节点、热备节点列表及 `replaceSpec` |
| `POST /api/admin/alliance/replace` | `operator+` | 更新或清空联盟服 `replace_server` 覆写表（写入 etcd 并立即全集群热生效）+ 写审计 |

#### （五）玩家查询与发奖（`player`） & 区服状态管理（`sector`）
| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /api/admin/players` | 已登录 | 支持按 `account`、`playerId`、`serverId` 检索：先查 `global.db_account` 定位角色归属服，再经 `rpc.CallGame` 读取目标服角色实时摘要（等级、战力、联盟、所在服/是否在 KvK、主城坐标、资源与在线状态） |
| `POST /api/admin/players/grant` | `operator+` | 向指定账号/玩家发放资源、道具、兵力或体力（走 `rpc.CallGame` 至目标服 `PlayerActor` 串行入账）+ 写审计 |
| `GET /api/admin/sectors` | 已登录 | 查询全部区服列表（服号、名称、状态、当前注册/在线人数、节点在线状态） |
| `PUT /api/admin/sectors/{serverId}/status` | `operator+` | 修改区服状态（正常 / 维护 / 推荐 / 关闭注册）+ 写审计 |

### 4.5 配套基础设施修复：`node_subscriber.go` 日志刷屏治理

在 `server/common/rpc/alliance_router.go` 与 `server/common/rpc/node_subscriber.go` 中：
- `AllianceRouter.ApplyReplaceSpec(rawSpec string) (changed bool, err error)` 返回是否真正发生变更（规范化后的 `normalized != allianceRouter.replaceRaw`）；
- `NodeSubscriber.applyAllianceReplaceSpec` 仅在 `changed == true`（或首次加载且非空）时打印 `slog.Info("alliance routing replace spec synced", ...)`，彻底消除全集群 12+ 节点每 5 秒打印空覆写日志的刷屏问题。

---

## 5. 前端 `insight_admin`（Vue 3 + Element Plus）设计

### 5.1 技术栈与目录结构

- **框架**：Vue 3.5 + Vite 6 + TypeScript 5.7 + Pinia + Vue Router 4 + Element Plus + `@element-plus/icons-vue`
- **代码编辑器**：CodeMirror 6（`codemirror` + `@codemirror/lang-json` + `@codemirror/theme-one-dark`）
- **HTTP 客户端**：原生 `fetch` 轻量封装或 `axios`（统一注入 Bearer Token、自动处理 `401` 跳登录、统一弹出业务错误提示）

```text
insight_admin/
├── package.json
├── vite.config.ts               # dev 代理 /api/admin -> http://127.0.0.1:30500；build 输出 dist/
├── build.bat                    # 独立一键重编前端并同步至 deploy/data/insight/admin_dist
├── index.html
└── src/
    ├── main.ts
    ├── router/index.ts          # 路由与侧边栏菜单（含一期可用 + 二期占位 meta.phase2）
    ├── stores/auth.ts           # Token、当前用户、角色权限、首次改密状态
    ├── api/                     # auth.ts / etcd.ts / nodes.ts / ops.ts / player.ts / sector.ts
    ├── layout/                  # 侧边栏 + 顶栏（改密/登出/角色徽章）+ 主内容区
    └── views/
        ├── login/index.vue      # 登录页
        ├── etcd/index.vue       # 核心：etcd 可视化管理工作台（完全替代 etcdkeeper）
        ├── nodes/
        │   ├── index.vue        # 集群节点健康与资源总览
        │   └── actors.vue       # 单节点 Actor 邮箱与消息耗时明细
        ├── ops/
        │   ├── clock.vue        # 全局逻辑时钟控制
        │   ├── kvk.vue          # KvK 五阶段控制面板
        │   └── alliance.vue     # 联盟服槽位与热备覆写面板
        ├── player/index.vue     # 玩家查询与 GM 发奖
        ├── sector/index.vue     # 区服状态管理
        ├── audit/index.vue      # 操作审计日志
        ├── users/index.vue      # GM 用户管理（仅 super_admin 可见）
        └── placeholder/index.vue# 二期功能占位页（邮件 / 公告 / 封禁 / 白名单）
```

### 5.2 etcd 可视化管理工作台交互设计（`views/etcd/index.vue`）

完全覆盖原 `etcdkeeper` 全部日常操作，并针对游戏集群运维大幅提升体验：
1. **顶部工具条**：
   - 端点选择器：默认显示并直连 `集群默认 etcd (etcd:2379)`，支持输入框临时切换外部 `host:port` 并一键切回默认；
   - 集群状态徽标：实时显示 `etcd 版本`、`Member 名称`、`DB 大小`、`Key 总数` 与刷新按钮；
   - 视图切换：`目录树模式（按 / 折叠）` / `平铺列表模式`，外加前端实时关键字筛选 + 前缀过滤（快捷一键筛选 `/simplegoactor/nodes/`、`/simplegoactor/routing/`、`/`）。
2. **左侧节点浏览器（30% 宽，可拖拽调宽）**：
   - Element Plus `el-tree` / `el-table` 展示目录与叶子节点，支持右键或行内快捷按钮：新建子节点、复制 Key 路径、删除节点/递归删前缀目录。
3. **右侧键值编辑器（70% 宽）**：
   - 顶栏显示完整 Key 路径、模式切换（JSON / 纯文本）、**一键 JSON 格式化与语法校验**、`保存`、`删除`、`新建 Key`；
   - 主体采用 **CodeMirror 6**，支持行号、括号匹配、JSON 折叠与快捷键搜索；
   - 底栏实时展示 `CreateRevision`、`ModRevision`、`Version`、`Lease ID` 与动态倒计时 `TTL`（无租约显示“永久”）；
   - **安全护栏**：当修改或删除 `/simplegoactor/nodes/*` 或 `/simplegoactor/routing/*` 时，弹出红色高亮二次确认框提示影响范围，确认后才提交并记录审计。

---

## 6. Docker 集成与构建部署流水线

### 6.1 `deploy/docker-compose.yml` 与 `.env` 变更

在 `deploy/docker-compose.yml` 新增 `insight` 服务（与 `portal` / `game` 复用同一个 `alpine:3.20` 镜像与 `gameserver` 静态二进制，**无需 Dockerfile**）：

```yaml
  insight:
    <<: *gameserver-common
    container_name: simplegoactor-insight
    command: ["/app/gameserver", "--kind=insight", "--id=1", "--config=/app/config/default.yaml"]
    environment:
      NODE_KIND: insight
      NODE_ID: "1"
      NODE_SERVER_ID: "1"
      NODE_PRIVATE_IP: insight
      NODE_PUBLIC_IP: ${NODE_PUBLIC_IP:-127.0.0.1}
      RPC_CONFIG_PORT_OFFSET: ${RPC_CONFIG_PORT_OFFSET:-10000}
      ETCD_ENDPOINTS: etcd:2379
      MONGO_URI: mongodb://mongodb:37017
      MONGO_DB_PREFIX: simplegoactor
      INSIGHT_ADMIN_DIST: /app/admin_dist
      INSIGHT_ADMIN_INIT_PASSWORD: ${INSIGHT_ADMIN_INIT_PASSWORD:-admin123}
      INSIGHT_JWT_SECRET: ${INSIGHT_JWT_SECRET:-simplegoactor-insight-dev-secret}
      LOG_LEVEL: ${LOG_LEVEL:-info}
      LOG_FORMAT: ${LOG_FORMAT:-text}
    volumes:
      - ./data/gameserver/bin/gameserver:/app/gameserver:ro
      - ./data/gameserver/config/default.yaml:/app/config/default.yaml:ro
      - ./data/gameserver/config/json:/app/config/json:ro
      - ./data/insight/admin_dist:/app/admin_dist:ro
    ports:
      - "${INSIGHT_HTTP_HOST_PORT:-30500}:20500"
      - "${INSIGHT_RPC_HOST_PORT:-31500}:21500"
    depends_on:
      etcd:
        condition: service_healthy
      mongodb:
        condition: service_healthy
```

### 6.2 前端构建与 `deploy/start.bat` 集成

- **`insight_admin/build.bat`**（独立脚本，按需重编前端）：优先使用宿主机 Node（`npm ci` / `npm install` + `npm run build`），若宿主机无 Node 自动降级使用华为云 SWR `node:22-alpine` 容器构建，并将 `insight_admin/dist/` 全量同步至 `deploy/data/insight/admin_dist/`（前端改动后只需跑这个脚本，**无需重编 Go 与重启容器**，浏览器刷新即生效）。
- **`deploy/start.bat` 集成**：
  - `[1/4]` Docker 编译并单测 `gameserver`（沿用现有流程）；
  - `[2/4]` 检查 `deploy/data/insight/admin_dist/index.html` 是否存在（或传 `--rebuild-admin` 参数），缺失时自动调用 `insight_admin/build.bat --no-pause` 完成打包同步；
  - `[3/4]` 启动 `etcd` + `mongodb`；
  - `[4/4]` 启动全量 **15 容器**（`center`、`alliance1~4`、`game1~5`、`game1001`、`portal`、**`insight`**），末尾打印运维后台入口：`http://127.0.0.1:30500`。
- **`deploy/stop.bat` 同步更新**：逆序先停 `insight` 与 `portal`，再停 `game1~5`、`game1001`、`alliance1~4`、`center`，最后 `docker compose down`。

---

## 7. 分阶段实施路线与验收标准

### 阶段 1：基础设施扩展与日志修复
1. `etcd.NodeKindInsight`、`NodeConfig` 端口、`default.yaml` 配置与 `server/server/main.go` 节点路由分支接入。
2. `common/mongo/db.go` 扩展第 4 逻辑库 `simplegoactor_insight` 与 `db_gm_user / db_gm_session / db_gm_operation_log` 集合与索引。
3. `common/actor` 新增轻量无锁原子指标 + 通用 gRPC `GetRuntimeStats` 节点运行态上报接口。
4. 修复 `common/rpc/alliance_router.go` + `node_subscriber.go` 每 5 秒刷屏日志，并补充单元测试。
5. 扩展 `TestAllNodeKindsDIWiring` 覆盖 `NodeKindInsight` 全部 DI 装配校验。

### 阶段 2：Go 后端 `server/insight` 一期全量实现
1. `gateway`：HTTP 服务、SPA 静态托管（含路径穿越防护与缓存头）、JWT + DB Session 双重鉴权与审计中间件。
2. `auth`：默认超管 `admin` 引导、登录/登出/改密、GM 用户 CRUD、审计日志分页查询。
3. `etcdadmin`：复用 `EtcdService` + 外部端点临时切换 + 目录树/平铺查询 + Key 详情/TTL + Put/Delete 危险确认与审计。
4. `nodestatus`、`ops`（时钟/KvK/联盟热备路由）、`player`（跨服查询与发奖）、`sector`（区服状态管理）。

### 阶段 3：前端 `insight_admin`（Vue 3 + Element Plus + CodeMirror 6）实现
1. 搭建工程、布局、路由权限守卫、登录与首次改密流程。
2. 实现一期全部页面（重点打磨 **etcd 可视化工作台**、节点/Actor 监控、时钟/KvK/联盟路由、玩家发奖、区服、审计与用户管理）及二期菜单占位页。
3. 编写 `insight_admin/build.bat` 并验证构建产物接入 `insight` 同端口托管。

### 阶段 4：15 容器联调验收与清理
1. 更新 `deploy/docker-compose.yml`、`deploy/.env`、`deploy/start.bat`、`deploy/stop.bat` 与 `AGENTS.md`。
2. Docker 内执行全量 `go vet ./...` 与 `go test ./...`，启动 15 容器集群。
3. 浏览器实测 `http://127.0.0.1:30500`：
   - 登录 `admin` -> 鉴权与刷新 SPA 路由不 404；
   - etcd 页面自动加载 `/simplegoactor/nodes/*`、查看/格式化/修改/删除 Key、TTL 显示、危险路径二次确认、外部端点切换、审计日志可查；
   - 节点/Actor 监控、逻辑时钟快进、KvK 推进、联盟路由切换、玩家发奖、区服状态均全链路生效；
   - 确认各服日志不再每 5 秒刷 `alliance routing replace spec synced`。
4. **验收通过后彻底删除根目录 `E:\03_my_github\SimpleGoActor\etcdkeeper/` 目录**，保证仓库清爽无重复工具。
