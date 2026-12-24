# 04. 基于 Etcd 的 Nacos 风格配置中心与 Insight 配置管理架构设计

> **文档编号**：`04`  
> **目标路径**：`E:\03_my_github\SimpleGoActor\server\biz\04_基于Etcd的Nacos风格配置中心与Insight配置管理架构设计.md`  
> **当前状态**：**架构设计已达成共识（待评审确认后进入编码实施）**  
> **设计依据**：
> - 对标参考仓库 `E:\work\server\code` 的 Nacos 配置管理体系（`Nacos.kt` / `ConfigLoader.kt` / `IConfig.kt` / `GameConfigService.kt` / `GameConfigManager.kt` 与 `conf/*.yml` 拆分实践）；
> - 延续 `SimpleGoActor` **零 Nacos / 零 Redis 极简中间件栈**，直接基于集群已有 **etcd v3** + **MongoDB（`simplegoactor_insight` 运维库）** 构建完整对标 Nacos 生产体验的配置中心；
> - 严格遵循 [AGENTS.md](file:///E:/03_my_github/SimpleGoActor/AGENTS.md) 规范（单一二进制 `gameserver`、零 `init()` 注册、单结构体单文件、无锁并发读取、`Controller -> Service -> Manager` DI 装配、四层严格逻辑分库隔离、纯 Docker 编译部署）。

---

## 1. 架构访谈共识总览

经逐层设计访谈，以下 9 项核心架构决策均已达成共识并锁定：

| 序号 | 决策维度 | 已确认最终方案 |
|---|---|---|
| **Q1** | **底层存储与历史版本** | **etcd 存生效态 YAML + MongoDB（`simplegoactor_insight`）存元数据与历史版本**：业务节点仅连 etcd 即可毫秒级拉取与 Watch 热更；MongoDB 永久保存命名空间、配置描述/标签、发布历史快照与操作人，支持任意历史版本 Diff 与一键回滚，不受 etcd `--auto-compaction-retention=1` 小时级压缩限制。 |
| **Q2** | **配置维度与 etcd 路径** | **完整 Nacos 三元组（Namespace + Group + DataID，统一带 `.yml` 后缀）**：路径规范 `{keyPrefix}/config/{namespace}/{group}/{dataId}`（如 `/simplegoactor/config/public/DEFAULT_GROUP/debug.yml`），支持多命名空间隔离、按 Group 分类，并支持**可选节点/服级 Group 覆盖回退**（如 `game-1001` 优先于 `DEFAULT_GROUP`）。 |
| **Q3** | **YAML 拆分与启动顺序** | **渐进拆分为独立 `*.yml`（对齐参考版）**：保留极简本地引导文件 `config/bootstrap.yaml`（仅含 etcd 连接、namespace/group、本节点身份），其余拆为独立 `mongo.yml / net.yml / insight.yml / log.yml / debug.yml / deploy.yml`；启动顺序调整为：**先连 etcd 并初始化配置中心 → 加载冷/热 YAML 配置 → 启动 Mongo/gRPC/业务 → 服务就绪后再注册节点健康租约**。 |
| **Q4** | **加载优先级与 `_default` 模板** | **三层优先级 + 参考版 `_default` 模板机制**：`etcd 远程配置 > 外部挂载目录 > Go embed.FS 内嵌默认`；远程缺失 `{dataId}` 时回退本地，并通过 etcd 事务自动上报 `{stem}_default.yml` 模板（程序永远只读 `{dataId}`，绝不读 `_default`）；Insight 列表区分「生效配置」与「默认模板」，支持一键「基于模板创建生效配置」。环境变量仅覆盖本机引导/网络身份参数，不遮蔽已托管的远程业务配置。 |
| **Q5** | **首批配置清单与热更范围** | **双层分类**：① **冷加载（启动读一次，改后需重启）**：`mongo.yml`、`net.yml`、`insight.yml`；② **动态热更新（Watch + `atomic.Pointer[T]` 无锁快照 + 校验失败保旧值）**：`log.yml`（联动 `slog.LevelVar` 全集群秒级切换日志级别）、`debug.yml`、`deploy.yml`。 |
| **Q6** | **Insight 菜单与 Etcd 模块关系** | **独立并列模块 + 清晰分工**：新增一级菜单「**配置中心**」（面向业务 YAML 规范发布、版本回滚、监听观测）；原「Etcd 配置管理」更名为「**Etcd 键值浏览**」（专用于底层原始 KV、节点租约、路由调试与切换外部端点），并在其危险路径守卫新增 `/config/` 提示。 |
| **Q7** | **对标 Nacos 监听查询** | **按需经现有公共 gRPC 并发拉取各在线节点配置快照**：扩展 `NodeRuntimeRpcService.GetConfigSnapshots`，Insight 打开某配置的「监听与生效状态」抽屉时，并发向所有在线节点拉取其内存状态（来源、生效 MD5、是否热更订阅、最后重载时间、最近解析错误、是否与 etcd 最新一致），零 etcd 键膨胀、100% 实时准确。 |
| **Q8** | **Insight 交互、校验与权限** | **全套 Nacos 生产级体验（一期全含）**：CodeMirror 6 YAML 语法高亮（`@codemirror/lang-yaml`）+ 后端已知 Schema 强校验（含 `KnownFields(true)` 拼写错误字段检测）+ 发布前 Diff 确认弹窗 + CAS 乐观锁防并发覆盖 + 历史版本 Diff 与一键回滚 + ZIP 导入导出/跨命名空间克隆 + 三级角色权限（`viewer` / `operator` / `super_admin`）。 |
| **Q9** | **双写一致性与 Docker 部署** | **以 etcd 为生效态唯一事实源 + 读时融合（Merge-on-Read）**：Insight 列表查询时实时合并 etcd 与 MongoDB 元数据（自动识别节点上报的 `*_default.yml` 模板与外部直写键）；Docker 改为整目录挂载 `./data/gameserver/config:/app/config:ro`，精简 `docker-compose.yml` 中遮蔽远程配置的 `LOG_LEVEL` / `MONGO_URI` 等静态环境变量。 |

---

## 2. 总体架构与双层存储拓扑

### 2.1 集群配置中心全景拓扑

```mermaid
flowchart TB
    Ops["运维人员 (Insight 浏览器 http://127.0.0.1:30500)"]

    subgraph InsightNode["insight 节点 (配置中心管控面)"]
        CfgAPI["cfgcenter 模块 (/api/admin/config/*)"]
        SchemaVal["YAML 语法 & KnownFields Schema 强校验"]
        Merger["读时融合引擎 (etcd 生效态 + Mongo 元数据)"]
        ListenerFanout["gRPC 扇出采集 (GetConfigSnapshots)"]
    end

    subgraph Storage["双层存储底座"]
        Etcd["etcd v3 (生效态唯一事实源 + 毫秒级 Watch 推送)"]
        Mongo["MongoDB simplegoactor_insight (命名空间 / 元数据 / 完整历史版本 / 审计)"]
    end

    subgraph ClusterNodes["全集群业务节点 (portal / center / alliance1~4 / game1~5 / game1001 / insight)"]
        Bootstrap["1. 本地加载 bootstrap.yaml (etcd 地址 + namespace + group + 节点身份)"]
        CfgClient["2. ConfigCenterService (Load[T] / Watch[T] / _default 模板上报)"]
        RuntimeHub["3. RuntimeConfigService (atomic.Pointer 无锁快照 + slog.LevelVar)"]
        RpcStat["4. NodeRuntimeRpcService (上报本节点实时配置快照与 MD5)"]
    end

    Ops -- "发布 / 回滚 / Diff / 导入导出 / 监听查询" --> CfgAPI
    CfgAPI --> SchemaVal
    SchemaVal -- "1. CAS 写入生效态 YAML" --> Etcd
    SchemaVal -- "2. 落库元数据 + 历史快照 + 审计日志" --> Mongo
    CfgAPI --> Merger
    Merger --> Etcd
    Merger --> Mongo
    CfgAPI --> ListenerFanout

    Bootstrap --> CfgClient
    CfgClient -- "启动 Get + 自动上报 *_default.yml + 长期 Prefix/Key Watch" --> Etcd
    CfgClient --> RuntimeHub
    ListenerFanout -- "并发 gRPC GetConfigSnapshots" --> RpcStat
    RpcStat -. "读取内存快照" .-> CfgClient
```

### 2.2 etcd Key 路径规范（严格三元组）

统一挂载在现有 `{keyPrefix}`（默认 `/simplegoactor`）之下，与服务注册 `/nodes/`、联盟热备路由 `/routing/` 物理隔离：

```text
{keyPrefix}/config/{namespace}/{group}/{dataId}
```

- **`namespace`**：命名空间 ID（小写字母/数字/短横线，如 `public`、`dev`、`staging`、`prod`；默认内置 `public`）。
- **`group`**：配置分组（大写/小写字母、数字、下划线、短横线，默认 `DEFAULT_GROUP`；支持节点/服级覆盖分组，如 `game-1001`、`game-1`、`portal`、`insight`）。
- **`dataId`**：配置文件名，**统一以 `.yml`（或 `.yaml`）结尾**：
  - 生效配置示例：`/simplegoactor/config/public/DEFAULT_GROUP/debug.yml`
  - 自动上报的默认模板示例：`/simplegoactor/config/public/DEFAULT_GROUP/debug_default.yml`
  - 单服覆写示例：`/simplegoactor/config/public/game-1001/debug.yml`（仅覆盖 1001 KvK 战场服）

### 2.3 节点/服级覆盖回退规则（Node/Server Override Fallback）

当某节点启动参数中配置了可选的 `override_group`（默认规则自动推导或由环境变量 `CONFIG_OVERRIDE_GROUP` 显式指定，例如 `game1001` 自动具备 `game-1001` 覆写槽位，其余节点默认为空或 `{kind}-{serverId}`）：

1. **读取优先级**：
   - 若 etcd 存在 `{keyPrefix}/config/{namespace}/{overrideGroup}/{dataId}` → 使用节点/服专属覆盖配置；
   - 否则若 etcd 存在 `{keyPrefix}/config/{namespace}/{group}/{dataId}`（默认 `DEFAULT_GROUP`）→ 使用全局共享配置；
   - 否则回退本地外部目录 `{configDir}/{dataId}` → 回退二进制内嵌 `embed.FS` 默认 `{dataId}`，并向 `{group}` 自动上报 `{stem}_default.yml` 模板。
2. **热更新 Watch 行为**：
   - 当配置了 `overrideGroup` 时，同时 Watch `{overrideGroup}/{dataId}` 与 `{group}/{dataId}`；
   - 任意一方发生 `PUT` 或 `DELETE` 事件时，按上述优先级重新求值（例如删除了 `game-1001/debug.yml` 专属覆写，1001 服自动无缝回落到 `DEFAULT_GROUP/debug.yml`！）。

### 2.4 双写一致性与「读时融合（Merge-on-Read）」策略

为防止“节点直接写 `*_default.yml` 到 etcd”或“运维临时通过 `etcdctl` / Etcd 键值浏览修改配置”造成双存储分裂，制定以下硬性一致性约束：

1. **写入顺序（etcd 优先，唯一事实源）**：
   - Insight 执行发布、回滚、删除时，**先校验 Schema 与 CAS 乐观锁 → 写入/删除 etcd 成功（拿到最新 `ModRevision`）→ 再异步/同步写入 MongoDB `db_cfg_item`、`db_cfg_history` 与 `db_gm_operation_log`**。
   - 若 etcd 写入失败，绝不污染 MongoDB 元数据与历史。
2. **读时融合（Merge-on-Read）**：
   - Insight 查询某命名空间配置列表时，实时从 etcd 拉取 `{keyPrefix}/config/{namespace}/` 下所有 Key，并与 MongoDB `db_cfg_item` 按 `(namespace, group, dataId)` 左外连接合并：
     - **已纳管生效配置**（etcd 与 Mongo 均有，且 MD5 一致）：正常展示描述、标签、版本号、最后修改人；
     - **默认模板**（`dataId` 以 `_default.yml` 结尾）：自动打上 `默认模板` 徽标，若同组尚无对应生效 `{name}.yml`，行操作展示高亮按钮「**启用为生效配置**」；
     - **外部变更/未纳管**（etcd 存在但 Mongo 无记录，或 etcd 内容 MD5 ≠ Mongo 记录的 MD5）：自动打上 `外部同步` 提示标签，点击编辑并保存发布一次即自动补齐元数据并纳入历史版本追踪。

---

## 3. 服务端配置中心内核与启动链路设计

### 3.1 本地 YAML 文件拆分方案（`server/config/`）

彻底告别单体大文件，拆分结构对标 `E:\work\server\code\common\src\main\resources\conf\`，并通过 `server/config/embed.go` 将所有默认 `.yml` 内嵌进 `gameserver` 二进制作为最终兜底：

```text
server/config/
├── bootstrap.yaml         # [纯本地引导] etcd 连接、namespace/group、本机节点身份默认值
├── mongo.yml              # [冷加载] MongoDB 连接 URI、分库前缀、连接超时
├── net.yml                # [冷加载] 端口偏移、各节点基础端口、联盟服固定分片槽位数(2^n)
├── insight.yml            # [冷加载] Insight 静态目录、JWT 密钥/过期时长、初始超管密码
├── log.yml                # [热更新] 全局 slog 日志级别(debug/info/warn/error)与输出格式
├── debug.yml              # [热更新] GM 调试接口开关、作弊发奖开关、协议详情日志字节上限等
├── deploy.yml             # [热更新] 区服默认命名模板、平台 ID、策划表外挂路径、维护公告文案
├── embed.go               # //go:embed *.yml json/*.json （内嵌默认配置与 Luban 策划表）
└── json/                  # Luban 11 张策划数值表 JSON（保持不变）
```

各拆分文件示例结构如下：

- **`bootstrap.yaml`（纯本地 `LoadLocal`，绝不上报配置中心）**：
  ```yaml
  node:
    kind: game
    id: 1
    server_id: 1
    server_mode: normal
    private_ip: 127.0.0.1
    public_ip: 127.0.0.1
  etcd:
    endpoints:
      - 127.0.0.1:42379
    key_prefix: /simplegoactor
    dial_timeout_sec: 5
    lease_ttl_sec: 10
    username: ""
    password: ""
  config_center:
    namespace: public
    group: DEFAULT_GROUP
    override_group: ""       # 可选：留空则默认按 "{kind}-{serverId}" 检查单节点覆写
    config_dir: config       # 外部本地兜底目录
    request_timeout_sec: 5
  ```

- **`mongo.yml`（冷加载）**：
  ```yaml
  uri: mongodb://127.0.0.1:47017
  database_prefix: simplegoactor
  connect_timeout_sec: 10
  ```

- **`net.yml`（冷加载）**：
  ```yaml
  port_offset: 0
  portal_base_http_port: 20000
  portal_base_rpc_port: 21000
  game_base_ws_port: 20100
  game_base_rpc_port: 21200
  center_base_rpc_port: 21300
  alliance_base_rpc_port: 21400
  alliance_shard_count: 4
  insight_base_http_port: 20500
  insight_base_rpc_port: 21500
  ```

- **`insight.yml`（冷加载）**：
  ```yaml
  admin_dist_dir: /app/admin_dist
  jwt_secret: simplegoactor-insight-dev-secret
  jwt_expire_hours: 24
  init_admin_password: admin123
  ```

- **`log.yml`（热更新 — 联动 `slog.LevelVar`）**：
  ```yaml
  level: info                # debug | info | warn | error（修改后全集群秒级无重启切换）
  format: text               # text | json（格式变更仅影响下次重启，级别即时生效）
  add_source: true
  ```

- **`debug.yml`（热更新 — 对标参考版 `debug.yml`）**：
  ```yaml
  gm_api_enable: true              # Portal 本地 /api/gm/* 调试接口开关
  gm_cmd_enable: true              # 玩家聊天/GM 命令开关
  protocol_detail_log_enable: false # 是否打印协议明文调试日志
  protocol_detail_log_size: 1024   # 协议日志截断字节上限
  battle_debug_log_enable: false   # SLG 团战详细回合日志开关
  ```

- **`deploy.yml`（热更新 — 对标参考版 `deploy.yml`）**：
  ```yaml
  sector_name_template: "经典%d服" # 新区服默认展示名模板
  platform_id: 0                   # 平台渠道 ID
  luban_json_dir: config/json      # 策划表外挂目录（空则走内嵌 embed.FS）
  maintenance_notice: "服务器正在例行维护中，请稍候重试" # 维护期统一提示语
  min_client_version: "1.0.0"      # 允许登录的最低客户端版本号
  ```

### 3.2 解决“鸡生蛋”：启动与停服顺序重构

对比参考版 `CommonStart.kt`（先 `Nacos.init()` → `GameConfigService.start()` → `Mongo.init()` → 业务启动 → `markStartupComplete()`），我们将 `EtcdService` 的「**建立 etcd 连接**」与「**注册本节点对外服务租约**」解耦为清晰的两阶段，彻底解决原 `OrderDatabase (-400)` 早于 `OrderEtcd (-250)` 的顺序冲突：

```mermaid
flowchart LR
    S1["1. main.go LoadBootstrap\n纯本地读 bootstrap.yaml + env + CLI"] --> S2["2. EtcdClientService\nOrder=-600\n连接 etcd v3 并探活"]
    S2 --> S3["3. ConfigCenterService\nOrder=-580\n冷加载 mongo/net/insight\n组装最终 AppConfig"]
    S3 --> S4["4. RuntimeConfigService\nOrder=-560\n加载并 Watch log/debug/deploy\n即时应用 slog.LevelVar"]
    S4 --> S5["5. ConfigService(Luban)\nOrder=-500\nMongoService(-400)\nGRPCServer(-300)"]
    S5 --> S6["6. 业务模块与 Actor\nOrder=-200 ~ 50\nNodeSubscriber / Cluster / SlgMap"]
    S6 --> S7["7. EtcdRegisterService\nOrder=80\n申请 Lease 注册健康节点\n网关开放流量(Order=100)"]
```

- **优雅停服严格逆序**：先停对外网关（100）→ 立即撤销 etcd 节点租约摘流（80）→ 业务 Actor 停服刷盘（50~-150）→ 停 gRPC（-300）→ 关 Mongo（-400）→ 取消所有配置中心 Watch 协程（-580）→ 最后关闭 etcd 客户端连接（-600）。
- **零侵入平滑兼容**：`AppConfig` 结构体继续作为 DI 单例提供给所有存量模块，其 `Mongo / Node(Port) / Insight / Log` 字段在 `ConfigCenterService.Init()` 阶段完成填充，**现有 `MongoService`、`GRPCServerService`、`Player/Map/Alliance` 等业务模块零破坏性改动**！

### 3.3 泛型 `ConfigCenterService` 核心 API（对标 `ConfigLoader.kt`）

新建包 `server/common/configcenter/`（严格遵循单结构体单文件规范）：

```text
server/common/configcenter/
├── config_center_service.go      # DI 生命周期服务：封装 Load / Watch / LoadLocal / Snapshot 查询
├── config_spec.go                # 强类型配置接口 IYamlConfig（DataID() + Validate() error）
├── config_snapshot.go            # 单份配置在当前节点的运行态元数据（来源、MD5、热更时间、错误）
├── runtime_config_service.go     # 对标 GameConfigService/GameConfigManager，托管 log/debug/deploy 无锁快照
├── schema_registry.go            # 已知配置 Schema 校验注册表（供服务端热更与 Insight 发布共复用）
└── config_center_test.go         # 优先级回退、_default CAS 上报、热更防坏配置、覆盖回退单测
```

1. **强类型配置契约 `IYamlConfig`（对标 Kotlin `IConfig`）**：
   - 每个配置结构体实现 `DataID() string`（如返回 `"debug.yml"`）与 `Validate() error`（自定义合法性校验，如 `alliance_shard_count` 必须为 $2^n$、`level` 必须为合法日志级别）。
   - 解析统一采用 `yaml.NewDecoder` + `KnownFields(true)`，拦截 YAML 拼写错误字段。
2. **三大泛型入口函数（与 `ConfigLoader.kt` 一一对应）**：
   - `LoadLocal[T IYamlConfig](configDir string) (*T, string, error)`：纯本地加载（外部目录 > `embed.FS`），专用于 `bootstrap.yaml` 与单元测试。
   - `Load[T IYamlConfig](configCenterService *ConfigCenterService) (*T, error)`：
     1. 依次尝试从 etcd 读取 `{overrideGroup}/{dataId}` → `{group}/{dataId}`；
     2. 若 etcd 均缺失，则从外部目录 `{configDir}/{dataId}` → 内嵌 `embed.FS` 读取本地默认内容；
     3. 解码并执行 `Validate()`；
     4. 若本次命中本地兜底（etcd 远程不存在生效配置），异步/同步通过 etcd `Txn(If(CreateRevision == 0)).Then(Put(defaultKey, rawYAML))` **原子 CAS 上报 `{stem}_default.yml` 模板**（仅当模板不存在或本节点为主引导时写入，避免 15 个容器并发重复写产生大量 revision）；
     5. 记录该配置在本节点的 `ConfigSnapshot`（`Source: "etcd" | "local" | "embed"`、`ActiveMD5`、`ActiveGroup`、`ModRevision`）。
   - `Watch[T IYamlConfig](configCenterService *ConfigCenterService, onUpdate func(*T)) (*T, error)`：
     1. 先调用 `Load[T]` 获取初始配置；
     2. 启动独立 Watch 协程监听 `{group}/{dataId}`（及可选 `{overrideGroup}/{dataId}`），支持断流自动重连；
     3. 收到变更事件后：重新按优先级求值 → 解析 YAML + `Validate()` → **若解析或校验失败，记录 `LastError` 并打印 `slog.Error`，严格保留旧快照绝不覆盖**；若成功，计算新 MD5、更新快照并回调 `onUpdate(newCfg)`。
3. **无锁运行期访问（严格遵守 `AGENTS.md` 无互斥锁红线）**：
   - `RuntimeConfigService` 内部对 `LogConfig`、`DebugConfig`、`DeployConfig` 均持有 `atomic.Pointer[T]`：
     - `runtimeConfigService.Debug() *config.DebugConfig`
     - `runtimeConfigService.Deploy() *config.DeployConfig`
     - `runtimeConfigService.Log() *config.LogConfig`
   - 任意 Actor 或协程高频读取配置均为纳秒级无锁原子指针解引用，零锁竞争。
   - `server/common/logging/logging.go` 升级为持有一个 `slog.LevelVar`，`log.yml` 热更时调用 `logging.SetLevel(newLogConfig.Level)` 即刻全进程生效。

### 3.4 gRPC 监听查询协议扩展（`protobuf/rpc/runtime_rpc.proto`）

在现有 `NodeRuntimeRpcService` 中新增一个轻量 RPC（5 类节点共用 `common/rpc` 挂载，零重复代码）：

```protobuf
service NodeRuntimeRpcService {
  rpc GetRuntimeStats(NodeGetRuntimeStatsAsk) returns (NodeGetRuntimeStatsAnswer);
  // 查询当前节点所有已加载/监听的配置中心快照（对标 Nacos 监听查询）
  rpc GetConfigSnapshots(NodeGetConfigSnapshotsAsk) returns (NodeGetConfigSnapshotsAnswer);
}

message NodeGetConfigSnapshotsAsk {
  string namespace = 1; // 可选过滤命名空间（空返回全部）
  string group     = 2; // 可选过滤分组
  string data_id   = 3; // 可选过滤指定 dataId
}

message NodeConfigSnapshotItem {
  string namespace      = 1;  // 命名空间
  string group          = 2;  // 实际生效分组（DEFAULT_GROUP 或 overrideGroup）
  string data_id        = 3;  // 配置文件名（如 debug.yml）
  string source         = 4;  // 当前生效来源：etcd | local | embed
  string active_md5     = 5;  // 当前生效内容 MD5
  int64  mod_revision   = 6;  // etcd ModRevision（本地兜底时为 0）
  bool   hot_reloadable = 7;  // 是否已订阅 Watch 热更新
  int64  last_reload_ms = 8;  // 最后一次加载/热更时间戳（毫秒）
  string last_error     = 9;  // 最近一次热更解析/校验失败原因（正常为空）
}

message NodeGetConfigSnapshotsAnswer {
  string                          node_kind      = 1;
  int32                           node_id        = 2;
  int32                           server_id      = 3;
  string                          process_name   = 4;
  string                          namespace      = 5;
  string                          default_group  = 6;
  string                          override_group = 7;
  repeated NodeConfigSnapshotItem items          = 8;
}
```

---

## 4. MongoDB `simplegoactor_insight` 扩展 Schema

严格遵循四层逻辑分库边界，仅在 `insight` 独占的 **`simplegoactor_insight`** 库中新增 3 张集合（单结构体单文件置于 `server/common/db/`）：

1. **`db_cfg_namespace.go`（集合 `db_cfg_namespace`）**
   - `ID string`（`_id`，命名空间唯一标识，如 `"public"`、`"dev"`、`"prod"`）
   - `Name string`（展示名称，如 `"默认命名空间 (public)"`）
   - `Description string`（用途说明）
   - `BuiltIn bool`（`public` 为 `true`，禁止删除）
   - `CreatedBy string` / `CreatedAt int64` / `UpdatedAt int64`
   - 启动初始化：若不存在 `"public"` 自动幂等引导。

2. **`db_cfg_item.go`（集合 `db_cfg_item`）**
   - `ID string`（`_id`，组合主键 `"{namespace}::{group}::{dataId}"`）
   - `Namespace string`（索引 `idx_ns_group_dataid`）
   - `Group string`
   - `DataID string`
   - `Format string`（默认 `"yaml"`，兼容 `"json"` / `"text"`）
   - `Description string`（配置用途描述）
   - `Tags []string`（标签数组，如 `["hot-reload", "core"]`）
   - `ContentMD5 string`（最新一次经 Insight 发布的正文 MD5，用于读时融合检测外部变更）
   - `Version int64`（逻辑递增版本号，每次发布/回滚 +1，兼作 CAS 乐观锁版本）
   - `EtcdModRevision int64`（对应 etcd 写入后的 `ModRevision`）
   - `HotReloadable bool`（是否为已知热更配置）
   - `UpdatedBy string` / `UpdatedAt int64` / `CreatedAt int64`

3. **`db_cfg_history.go`（集合 `db_cfg_history`）**
   - `ID int64`（`_id`，来自全局发号器 `DbIdSeq`）
   - `Namespace string`（复合索引 `idx_cfg_hist_lookup`: `(namespace, group, dataId, version desc)`）
   - `Group string`
   - `DataID string`
   - `Version int64`（对应发布版本号）
   - `OpType string`（`"CREATE"` | `"UPDATE"` | `"ROLLBACK"` | `"DELETE"` | `"IMPORT"` | `"PROMOTE_DEFAULT"`）
   - `Content string`（本次变更后的完整 YAML 原文；`DELETE` 时存删除前快照，支持误删恢复！）
   - `PrevContent string`（变更前完整 YAML 原文，便于单条历史直接查看前后 Diff）
   - `ContentMD5 string`
   - `EtcdModRevision int64`
   - `Remark string`（运维填写的变更说明 / 回滚来源版本号）
   - `Operator string` / `RemoteIP string` / `CreatedAt int64`

---

## 5. Insight 后端 `server/insight/modules/cfgcenter` 模块设计

### 5.1 目录结构（严格单结构体单文件 + `Controller -> Service -> Manager`）

```text
server/insight/modules/cfgcenter/
├── cfg_center_service.go                # 对外领域服务入口（DI 注册）
├── controller/
│   └── cfg_center_controller.go         # /api/admin/config/* 路由注册与权限守卫
├── manager/
│   ├── cfg_namespace_manager.go         # 命名空间 CRUD 与统计
│   ├── cfg_item_manager.go              # 读时融合查询、Schema 强校验、CAS 发布、模板一键启用、删除
│   ├── cfg_history_manager.go           # 历史版本分页、Diff 原文查询、一键回滚与误删恢复
│   ├── cfg_listener_manager.go          # 并发 gRPC 扇出采集在线节点配置快照与一致率统计
│   └── cfg_transfer_manager.go          # ZIP 批量导出、ZIP/单文件批量导入（跳过/覆盖）与跨命名空间克隆
└── model/                               # 每结构体独立 1 文件
    ├── cfg_namespace_item.go
    ├── save_namespace_request.go
    ├── cfg_item_summary.go              # 列表项（含 isDefaultTemplate / syncSource / hotReloadable / version）
    ├── cfg_item_detail.go               # 详情项（含 content / md5 / version / schemaInfo）
    ├── publish_cfg_request.go           # 含 expectedVersion(CAS) / remark / validateSchema
    ├── promote_default_request.go       # 基于 *_default.yml 一键创建生效配置
    ├── rollback_cfg_request.go
    ├── cfg_history_item.go
    ├── cfg_listener_node_item.go        # 单节点监听生效态视图
    ├── cfg_listener_response.go
    ├── clone_cfg_request.go
    └── import_cfg_result.go
```

### 5.2 REST API 契约与三级 RBAC 权限矩阵

统一挂载在 `/api/admin/config/*`，复用现有 JWT + `db_gm_session` 双重鉴权，所有写操作强制记录至现有 `db_gm_operation_log`（`module = "config"`）：

| 方法与路径 | 角色权限 | 功能说明 |
|---|---|---|
| `GET /api/admin/config/namespaces` | `viewer+` | 查询全部命名空间列表及各命名空间下配置数统计 |
| `POST /api/admin/config/namespaces` | `super_admin` | 新建命名空间（校验命名空间 ID 合法性与唯一性） |
| `PUT /api/admin/config/namespaces/{id}` | `super_admin` | 修改命名空间名称与说明 |
| `DELETE /api/admin/config/namespaces/{id}` | `super_admin` | 删除空命名空间（禁止删除内置 `public` 或仍有配置的命名空间） |
| `GET /api/admin/config/items` | `viewer+` | 读时融合查询配置列表（支持按 `namespace`、`group`、`dataId` 关键字、`tag`、是否含 `_default` 模板筛选） |
| `GET /api/admin/config/item` | `viewer+` | 获取单条配置完整 YAML 正文、MD5、版本号、etcd Revision、是否属于已知 Schema 与热更标识 |
| `POST /api/admin/config/validate` | `operator+` | 仅执行 YAML 语法 + 已知 Schema（`KnownFields` + `Validate()`）预校验，返回精准行号/字段错误，不落盘 |
| `POST /api/admin/config/publish` | `operator+`（改 `mongo.yml` / `insight.yml` 需 `super_admin`） | 强校验 YAML & Schema → 校验 CAS `expectedVersion` / `expectedMd5` 防并发覆盖 → 写 etcd → 写 `db_cfg_item` & `db_cfg_history` & 审计日志 |
| `POST /api/admin/config/promote-default` | `operator+` | 基于某条 `*_default.yml` 模板一键创建/启用对应生效配置 `{name}.yml`（写入 etcd 并生成 `PROMOTE_DEFAULT` 历史记录） |
| `DELETE /api/admin/config/item` | `super_admin` | 删除指定配置（写入 `DELETE` 类型历史快照保留删前内容以便恢复 → 删除 etcd → 删除元数据 → 写审计） |
| `GET /api/admin/config/history` | `viewer+` | 分页查询指定 `(namespace, group, dataId)` 的全部历史变更记录 |
| `GET /api/admin/config/history/{id}` | `viewer+` | 获取指定历史版本详情（含 `content` 与 `prevContent`，支持与当前生效态或任意版本 Diff） |
| `POST /api/admin/config/rollback` | `operator+`（基础设施配置需 `super_admin`） | 将配置回滚至指定 `historyId` 快照（重新校验 → 写 etcd → 生成新版本 `ROLLBACK` 历史记录 → 写审计） |
| `GET /api/admin/config/listeners` | `viewer+` | 参数：`namespace`、`group`、`dataId`；并发经 gRPC 调用所有在线节点 `GetConfigSnapshots`，聚合展示各节点生效 MD5、来源、同步状态（`SYNCED` / `OUT_OF_SYNC` / `LOCAL_FALLBACK` / `ERROR`）与最近错误 |
| `GET /api/admin/config/export` | `viewer+` | 将指定命名空间（可选按 group / dataId 列表过滤）打包导出为标准 `.zip`（目录结构 `{group}/{dataId}`） |
| `POST /api/admin/config/import` | `operator+` | 上传 `.zip` 或单个 `.yml` 批量导入（策略：`abort` 遇重中止 / `skip` 跳过已存在 / `overwrite` 覆盖并留历史），返回逐条导入报告 |
| `POST /api/admin/config/clone` | `operator+` | 将选中配置项批量克隆至目标命名空间（支持冲突策略 `skip` / `overwrite`） |

### 5.3 现有 `etcdadmin` 模块安全联动

- 在 `server/insight/modules/etcdadmin/manager/etcd_admin_manager.go` 中新增敏感路径片段 `dangerConfigSubPath = "/config/"`：
  - `isDangerKey` 同步覆盖 `/nodes/`、`/routing/` 与 **`/config/`**；
  - 当用户在「Etcd 键值浏览」中尝试直接修改或删除 `/simplegoactor/config/...` 路径时，触发红色二次确认弹窗提示：「该路径由配置中心托管，直接修改底层 KV 将绕过 YAML 强校验与历史版本记录，建议前往『配置中心』规范编辑」。

---

## 6. Insight 前端 `server/insight_admin` 设计

### 6.1 依赖增量与导航菜单调整

- **新增轻量依赖**：
  - `@codemirror/lang-yaml`：为现有 `CodeEditor.vue` 扩展 `language?: 'json' | 'yaml' | 'text'`，原生支持 YAML 语法高亮、缩进与代码折叠；
  - `diff`（纯 JS 行级文本 Diff 库，体积极小）或自研轻量 LCS 行 Diff 组件：用于「发布前变更确认 Diff 弹窗」与「历史版本左右对比视图」。
- **侧边栏菜单调整（`MainLayout.vue` + `router/index.ts`）**：
  1. **新增一级菜单「配置中心」**（`/config`，置顶或排第一位，并设为登录后默认首页；内含二级 Tab 或子路由：`配置列表`、`命名空间管理`）；
  2. **原「Etcd 配置管理」更名为「Etcd 键值浏览」**（`/etcd`，功能与底层调试体验完全保留）。

### 6.2 「配置中心」核心页面交互设计

```text
server/insight_admin/src/views/config/
├── index.vue                  # 配置中心主工作台（顶部命名空间切换栏 + 筛选工具条 + 配置表格）
├── ConfigEditorDrawer.vue     # 新建 / 编辑抽屉（CodeMirror 6 YAML 编辑器 + 实时预校验 + 发布前 Diff 弹窗）
├── ConfigHistoryDrawer.vue    # 历史版本抽屉（版本时间轴 + 与当前/上版本并排 Diff + 一键回滚）
├── ConfigListenersDrawer.vue  # 监听与生效状态抽屉（在线节点表格 + 一致率进度条 + 异常错误高亮）
├── ConfigDiffView.vue         # 复用左右/行内 YAML Diff 高亮对比组件
└── NamespaceDialog.vue        # 命名空间管理弹窗（新建/编辑/删除，内置 public 锁定）
```

核心交互闭环：
1. **顶部命名空间条（对标 Nacos 经典样式）**：横向 Pill Tab 展示全部命名空间（`public` / `dev` / `prod`...），右侧附「管理命名空间」按钮；切换命名空间即时刷新下方配置表。
2. **配置列表页**：
   - 筛选栏：Group 下拉/输入、DataID 模糊搜索、Tag 筛选、开关「显示 `*_default.yml` 默认模板」；
   - 工具按钮：`+ 发布新配置`、`批量导入 (ZIP/YML)`、`导出 ZIP`、`克隆到命名空间`、`刷新`；
   - 表格列：`DataID`（带 `热更新` 绿色徽标 / `需重启` 灰色徽标 / `默认模板` 橙色徽标 / `外部同步` 黄色徽标）、`Group`、`当前版本 & 短 MD5`、`描述与标签`、`最后修改人与时间`、`操作（详情/编辑、监听查询、历史版本、一键启用模板、删除）`。
3. **发布安全护栏（编辑器 + 发布前 Diff 确认）**：
   - 编辑时提供「语法与 Schema 校验」按钮，提前暴露 YAML 缩进错或字段拼写错；
   - 点击「发布」时，先弹出 **变更 Diff 对比确认框**（高亮本次增删改行 + 必填/选填「变更备注」+ 提示该配置是「全集群实时热生效」还是「需重启生效」），确认后携带 `expectedVersion` 提交，若期间他人已发布则返回冲突提示并引导重新拉取对比。
4. **监听与生效状态抽屉（对标 Nacos 监听查询）**：
   - 顶栏展示目标配置在 etcd 的最新 MD5、同步统计卡片（如 `已同步 12 / 12 节点`）；
   - 下方表格按节点展示：`节点进程名（game1~game1001 / center / portal / alliance1~4 / insight）`、`生效分组`、`生效来源（etcd/local/embed）`、`当前 MD5`、`同步状态徽标（已同步 / 滞后 / 本地兜底 / 解析失败）`、`最后重载时间`、`错误详情`。

---

## 7. Docker 部署与 `docker-compose.yml` 环境变量收敛

### 7.1 目录挂载与 `deploy/start.bat` 同步改造

- **`deploy/start.bat`**（步骤同步配置目录）：将 `server/config/` 下的 `bootstrap.yaml`、`*.yml` 与 `json/` 整目录拷贝至 `deploy/data/gameserver/config/`。
- **`deploy/docker-compose.yml`**：
  - `x-gameserver-common` 挂载由单文件改为整目录只读挂载：
    ```yaml
    volumes:
      - ./data/gameserver/bin/gameserver:/app/gameserver:ro
      - ./data/gameserver/config:/app/config:ro
    ```
  - 启动参数由 `--config=/app/config/default.yaml` 更新为 `--bootstrap=/app/config/bootstrap.yaml`（并保留 `--config` 作为兼容别名）。
  - **环境变量收敛（防止遮蔽远程配置）**：
    - 各容器**仅保留本机引导与网络身份类环境变量**：`NODE_KIND`、`NODE_ID`、`NODE_SERVER_ID`、`NODE_SERVER_MODE`、`NODE_PRIVATE_IP`、`NODE_PUBLIC_IP`、`RPC_CONFIG_PORT_OFFSET`、`ETCD_ENDPOINTS`、`CONFIG_NAMESPACE`（默认 `public`）、`CONFIG_GROUP`（默认 `DEFAULT_GROUP`）；
    - **移除**各容器上硬编码的 `MONGO_URI`、`MONGO_DB_PREFIX`、`LOG_LEVEL`、`LOG_FORMAT`、`INSIGHT_JWT_SECRET` 等已迁移至配置中心托管的静态环境变量，确保在 Insight 配置中心修改 `log.yml`、`debug.yml`、`mongo.yml` 等配置后能真实下发并生效！
  - `deploy/data/gameserver/config/mongo.yml` 在容器部署场景默认写入 Docker 内网地址 `uri: mongodb://mongodb:37017`（或 `start.bat` 同步时按 Docker 部署模板生成 `deploy/data/gameserver/config/mongo.yml`），确保首次启动零手工配置即可连上容器 MongoDB 并自动上报 `mongo_default.yml`。

---

## 8. 分阶段实施路线与验收标准

### 阶段 1：服务端配置中心内核与启动顺序重构
1. 拆分 `server/config/bootstrap.yaml` 与 6 份独立 `*.yml`，更新 `server/config/embed.go`。
2. 升级 `server/common/logging/logging.go` 支持 `slog.LevelVar` 动态热切换日志级别。
3. 将 `EtcdService` 拆分为连接底座（`Order = -600`）与节点健康注册（`Order = 80`），实现 `server/common/configcenter`（`LoadLocal` / `Load` / `Watch`、`_default` CAS 模板上报、Schema 注册校验、`RuntimeConfigService` 无锁快照）。
4. 扩展 `protobuf/rpc/runtime_rpc.proto` 新增 `GetConfigSnapshots` 并重导 Go Protobuf，接入公共 gRPC 服务。
5. 补充单元测试（三层回退、`_default` 上报、`overrideGroup` 回退、坏 YAML 热更保旧值、`TestAllNodeKindsDIWiring` 全 5 类节点装配校验）。

### 阶段 2：MongoDB Schema 与 Insight 后端 `cfgcenter` 模块
1. 在 `server/common/db/` 新增 `db_cfg_namespace.go`、`db_cfg_item.go`、`db_cfg_history.go`，并在 `common/mongo` 为 `simplegoactor_insight` 注册集合与索引。
2. 实现 `server/insight/modules/cfgcenter` 全量 `Controller / Service / Manager / Model` 与 RBAC 权限校验、CAS 乐观锁、读时融合、gRPC 监听查询、ZIP 导入导出与克隆。
3. 在 `server/insight/modules/etcdadmin` 补齐 `/config/` 危险路径二次确认提示。

### 阶段 3：Insight 前端 `server/insight_admin` 配置中心页面
1. 安装 `@codemirror/lang-yaml`（及轻量 Diff 工具），扩展 `CodeEditor.vue` 支持 YAML。
2. 实现「配置中心」全套页面与抽屉（列表、命名空间、编辑与发布前 Diff、历史版本 Diff 与回滚、监听与生效状态、导入导出/克隆），更新菜单（原「Etcd 配置管理」更名为「Etcd 键值浏览」）。
3. 执行 `insight_admin/build.bat` 校验 TypeScript 类型与生产构建通过。

### 阶段 4：15 容器 Docker 联调与端到端验收
1. 更新 `deploy/docker-compose.yml`、`deploy/start.bat` 与 `AGENTS.md`。
2. Docker 内执行全量 `go vet ./...` 与 `go test ./...`，一键启动 15 容器集群。
3. 端到端实测验证：
   - 首次冷启动后，打开 Insight「配置中心」自动看到节点上报的 `mongo_default.yml / net_default.yml / log_default.yml / debug_default.yml / deploy_default.yml / insight_default.yml` 默认模板；
   - 点击 `log_default.yml`「启用为生效配置」并将 `level` 改为 `debug`，通过发布前 Diff 弹窗提交后，打开「监听与生效状态」确认全部在线节点秒级变为 `SYNCED` 且容器日志即时输出 `DEBUG` 级日志；
   - 故意提交拼写错误字段（如 `levell: debug`）验证后端 Schema 校验拦截；
   - 修改 `debug.yml` 多次后，在历史版本页做 Diff 对比并一键回滚，验证节点秒级回切；
   - 为 `game-1001` 创建专属 `debug.yml` 覆写，验证仅 `game1001` 生效而 `game1~5` 保持 `DEFAULT_GROUP`；删除该覆写后 `game1001` 自动回落；
   - 测试 ZIP 导出与跨命名空间克隆；
   - 在「Etcd 键值浏览」尝试修改 `/simplegoactor/config/...` 确认触发二次确认保护弹窗。
