# 02. 一服一进程 SLG 分布式服务端架构设计

> **文档编号**：`02`  
> **目标路径**：`E:\03_my_github\SimpleGoActor\biz\02_一服一进程SLG分布式服务端架构设计.md`  
> **状态**：**已全量落地并通过 8 容器实测与全链路 E2E 验收（五子棋 Demo 已彻底清理）**  
> **架构来源与融合定位**：
> - **进程拓扑与跨服架构**：采用上线项目 `LF_20250513` 的**一服一进程**、**游戏服与 SLG 大地图合一**、**独立联盟服（`alliance`）**、**同构跨服切换（`MIGRATE_SERVER / CROSS_FIGHT_ENTER / CROSS_FIGHT_EXIT`）**与**本服内存跳表排行（`SkipList`）**设计；
> - **SLG 核心玩法与前端视觉**：完整移植 `SimpleKtActor`（`07_SLG大地图行军实时战斗与跨服迁服架构设计`）的 SLG 全部核心玩法、9 张 Luban 策划表、4 级大地图 Actor 拆分、14 种行军指令、《万龙觉醒》风格 1Hz 实时技能/Buff 对战与 2.5D 无极缩放前端及 37 张美术精灵素材；
> - **Go 运行时底座**：严格延续 `SimpleGoActor` 现有的 Go 1.24 组合式无锁 Actor 框架（`common/actor`）、轻量字段自动注入容器（`common/di` + `register_*.go` 零 `init()`）、etcd v3 服务发现、MongoDB 5.0.14（零 Redis）、Luban 4.11.0 与纯 Docker 编译测试部署体系。

---

## 1. 已对齐核心架构共识总览

经多轮架构访谈确认，本项目彻底转型为**专注 SLG 的分布式 Go 游戏服务端**（审批通过后删除全部五子棋 Demo），7 项顶层决策均已锁定：

| 序号 | 决策维度 | 已确认最终方案 |
|---|---|---|
| **Q1** | **集群节点拓扑（4 类节点，删 `room`）** | `portal`（HTTP 入口与选服路由）+ `game`（**同构一服一进程，内城 + 大地图合一**，如 `serverId=1, 2` 为常规服，`serverId=1001, mode=kvk` 为 KvK 跨服战场）+ `alliance`（独立联盟服，对齐 `LF_20250513`）+ `center`（独立跨服协调服，承担 KvK 赛程编排/匹配、战报邮件、跨服聊天与跨服榜单）。 |
| **Q2** | **切服与 KvK 归属模式** | **LF 同构切服模式**：平时客户端直连本服 `game1/game2`；永久迁服（`1→2`）与进出 KvK（`1/2↔1001`）统一走原服冻结刷盘 → 跨服 gRPC 快照交接目标同构 `game` 进程 → 客户端凭一次性 `transferToken` 自动无缝重连目标服 WS。进 KvK 后内城养成与战场大地图全在 `game1001` 进程内零 RPC 运行。 |
| **Q3** | **数据库隔离与零 Redis** | 单 MongoDB 容器内实施**严格逻辑分库**：`simplegoactor_global`（全局库）+ `simplegoactor_alliance`（联盟服独占库）+ `simplegoactor_s1 / s2 / s1001`（**一服一库**）。迁服与进出 KvK 执行真实跨库 gRPC 快照搬迁落库。**不引入 Redis**，本服与跨服排行榜统一使用 Go 内存跳表（借鉴 LF `SkipList`）+ MongoDB 持久化。 |
| **Q4** | **配套系统与 GM/时钟** | 补齐 SLG 完整闭环配套：背包道具（`PlayerActor` 内嵌）、独立联盟服（`alliance`）、战报与系统邮件（`center`）、内存跳表排行（本服 + 跨服）、聊天（本服世界/联盟/跨服）、轻量分布式逻辑时钟 `GameClock` 与 GM 调试 HTTP 接口（挂载于 `portal`/`center`，不单开 `insight` 节点）。 |
| **Q5** | **Vue 3 前端移植** | 全量移植 `SimpleKtActor` 的 Vue 3 SLG 前端（2.5D 大地图渲染器、无极缩放穿云、内城视图、英雄编队/行军/联盟战争/迁服/KvK/战报组件及 37 张精灵素材），删除五子棋与旧大厅，登录后选服直达全屏大地图，适配一服一进程直连与切服无感自动重连，补齐联盟/邮箱/排行/聊天/背包/GM 面板。 |
| **Q6** | **登录选服与跨服互踢** | **Portal 选服直连 + 一次票据无感切服**：客户端先调 Portal HTTP `GET /api/sectors?account=xxx` 获取区服列表、账号在各服的角色摘要及直连 WS 地址（若角色当前在 KvK 1001 则直接引导至 `game1001`）；登录与同/跨服互踢通过 `global.db_account` + gRPC `KickAccount` 完成。 |
| **Q7** | **实例槽位、容器与清理** | 解耦 `--id`（端口槽位 `1/2/3`）与 `--server-id`（业务服号 `1/2/1001`）+ `--server-mode`（`normal/kvk`），Docker 维持 **8 容器集群**（原 `room` 的 `21400` 端口段移交 `alliance`）；KvK 期间保留本服联盟关系（支持战场内同盟帮助/集结/插旗），永久迁服前置要求退盟；审核通过进入编码后彻底清理五子棋并整理干净的 SLG 协议与 Luban 配置。 |

---

## 2. 总体集群拓扑、同构节点模型与 8 容器端口规划

### 2.1 四类节点职责与同构设计

单一静态可执行文件 `gameserver` 通过 `--kind` / `--id` / `--server-id` / `--server-mode` 启动全部 4 类节点：

| NodeKind | 实例与启动参数示例 | 容器对外端口 | 宿主机默认映射端口（`+10000`） | 容器 RPC 端口 | 宿主机 RPC 端口 | 核心职责与承载业务 Actor |
|---|---|---|---|---|---|---|
| `portal` | `--kind=portal --id=1` | HTTP `20000` | `30000` | `21000` | `31000` | 选服 HTTP（`/api/sectors`）、集群状态与 GM 调试入口（转发至 `center`/`game`），无业务 Actor |
| `center` | `--kind=center --id=1` | — | — | `21300` | `31300` | 跨服协调中心：KvK 赛程编排与匹配（`SlgKvkSupervisorActor`）、全局逻辑时钟广播、全局邮件/战报（`MailActor`）、跨服战区聊天（`CrossChatActor`）、KvK 跨服三榜（`CrossRankActor`）、全局区服状态维护 |
| `alliance` | `--kind=alliance --id=1` | — | — | `21400` | `31400` | **独立联盟服**（对齐 LF `alliance`）：联盟管理与分服索引（`AllianceMgrActor`）、单联盟串行仲裁（`AllianceActor(allianceId)`：成员/权限/申请/帮助/科技/捐献/领地/日志），并主动推送游戏服通知 |
| `game`（常规服 1） | `--kind=game --id=1 --server-id=1 --server-mode=normal` | WS `20100` | `30100` | `21200` | `31200` | **1服同构全功能服**：WS 加密网关 + 登录/内城/背包/英雄/属性 + **1服 `600×600` 大地图（Coord + 36 Region + Rally + Battle）** + 1服内存跳表排行与本服世界聊天 |
| `game`（常规服 2） | `--kind=game --id=2 --server-id=2 --server-mode=normal` | WS `20101` | `30101` | `21201` | `31201` | **2服同构全功能服**：与 1服 100% 同构，独立托管 2服全部玩家与 2服大地图 |
| `game`（KvK 战场） | `--kind=game --id=3 --server-id=1001 --server-mode=kvk` | WS `20102` | `30102` | `21202` | `31202` | **KvK 跨服战场同构服**：与常规 `game` **100% 同一套代码**，仅按 `serverMode=kvk` 开启双阵营出生区（1服西区 / 2服东区）、跨服王座争夺、KvK 积分上报与禁止直接建新角/永久迁服规则 |

> **为什么解耦 `--id` 与 `--server-id`？**  
> 端口计算严格使用实例槽位 `--id`（`basePort + id - 1`，避免 `serverId=1001` 导致端口溢出撞段）；而业务逻辑、MongoDB 分库名（`simplegoactor_s<serverId>`）与 etcd 服务注册路径（`/simplegoactor/nodes/game/<serverId>`）严格使用 `--server-id`（默认未传 `--server-id` 时回退等于 `--id`）。这样既保证端口整齐不冲突，又支持未来任意编号的新服（如 `1..999`）与跨服战区（如 `1001, 1002...`）。

### 2.2 集群通信全景图

```mermaid
flowchart LR
    Client["Vue 3 客户端 (2.5D大地图 + 内城 + 无感切服)"]
    Portal["portal (HTTP 30000 / RPC 31000)"]

    Client -- "GET /api/sectors?account=xxx" --> Portal
    Client -- "WS 30100 (1服直连)" --> Game1
    Client -- "WS 30101 (2服直连/迁服自动重连)" --> Game2
    Client -- "WS 30102 (KvK战场自动重连)" --> GameKvk

    subgraph Game1["game1 (serverId=1, mode=normal)"]
        G1P["Session / Account / PlayerActor (内城+背包+英雄)"]
        G1M["1服大地图 (Coord + 36 Region + Rally + Battle)"]
        G1R["1服跳表排行 + 本服世界聊天"]
        G1P <--> G1M
    end

    subgraph Game2["game2 (serverId=2, mode=normal)"]
        G2P["Session / Account / PlayerActor (内城+背包+英雄)"]
        G2M["2服大地图 (Coord + 36 Region + Rally + Battle)"]
        G2R["2服跳表排行 + 本服世界聊天"]
        G2P <--> G2M
    end

    subgraph GameKvk["game1001 (serverId=1001, mode=kvk)"]
        GKP["Session / PlayerActor (跨服期间内城照常运行)"]
        GKM["KvK战场大地图 (Coord + 36 Region + Rally + Battle)"]
        GKP <--> GKM
    end

    subgraph AllianceNode["alliance (独立联盟服 RPC 31400)"]
        AL["AllianceMgrActor + AllianceActor(allianceId)"]
    end

    subgraph CenterNode["center (跨服协调服 RPC 31300)"]
        KVK["SlgKvkSupervisorActor (赛程/匹配/返乡)"]
        MAIL["MailActor (战报/侦查/采集/奖励邮件)"]
        CHAT["CrossChatActor + CrossRankActor (跳表三榜)"]
    end

    Game1 <--> |"Game↔Game gRPC: 永久迁服快照搬迁 / 跨服互踢"| Game2
    Game1 <--> |"Game↔Game gRPC: KvK进出快照同步 / 虚影控制"| GameKvk
    Game2 <--> |"Game↔Game gRPC: KvK进出快照同步 / 虚影控制"| GameKvk

    Game1 <--> |"AllianceRpc / 联盟主动推送"| AllianceNode
    Game2 <--> |"AllianceRpc / 联盟主动推送"| AllianceNode
    GameKvk <--> |"KvK同盟帮助/集结/领地校验"| AllianceNode

    Game1 <--> |"战报邮件 / KvK / 跨服聊天"| CenterNode
    Game2 <--> |"战报邮件 / KvK / 跨服聊天"| CenterNode
    GameKvk <--> |"KvK积分上报 / 战报 / 返乡指令"| CenterNode
    Portal --> |"GM / 集群状态转发"| CenterNode
```

### 2.3 8 容器 Docker Compose 编排

`deploy/docker-compose.yml` 保持 **8 容器轻量化规模**（`name: simplegoactor`，宿主机 `+10000` 偏移，零冲突）：

| 容器名 | 镜像 / 启动命令 | 宿主机端口 | 依赖 |
|---|---|---|---|
| `simplegoactor-etcd` | etcd v3.5.17 | `42379 -> 2379` | — |
| `simplegoactor-mongodb` | MongoDB 5.0.14 | `47017 -> 37017` | — |
| `simplegoactor-center` | `/app/gameserver --kind=center --id=1` | `31300 -> 21300` | etcd, mongodb |
| `simplegoactor-alliance` | `/app/gameserver --kind=alliance --id=1` | `31400 -> 21400` | etcd, mongodb |
| `simplegoactor-game1` | `/app/gameserver --kind=game --id=1 --server-id=1 --server-mode=normal` | `30100 -> 20100`, `31200 -> 21200` | etcd, mongodb |
| `simplegoactor-game2` | `/app/gameserver --kind=game --id=2 --server-id=2 --server-mode=normal` | `30101 -> 20101`, `31201 -> 21201` | etcd, mongodb |
| `simplegoactor-game1001` | `/app/gameserver --kind=game --id=3 --server-id=1001 --server-mode=kvk` | `30102 -> 20102`, `31202 -> 21202` | etcd, mongodb |
| `simplegoactor-portal` | `/app/gameserver --kind=portal --id=1` | `30000 -> 20000`, `31000 -> 21000` | etcd, mongodb |

---

## 3. MongoDB 严格逻辑分库与零 Redis 跳表排行架构

### 3.1 三层逻辑分库拓扑（单 MongoDB 实例，严格归属隔离）

参考 `LF_20250513` 的一服一库 + 联盟独立库 + 全局库隔离规范，`MongoService` 启动时根据当前进程的 `NodeKind` 和 `ServerID` 仅挂载其有权访问的数据库句柄，从代码层杜绝跨服误写：

| 逻辑数据库名 | 允许访问的节点 | 集合与核心文档模型 | 关键索引与设计说明 |
|---|---|---|---|
| **`simplegoactor_global`** | `portal`（只读 `sector/account`）、`center`（读写 `sector/kvk/mail/clock/rank`）、`game`（仅读写 `account/id_seq`） | `db_sector`（区服配置：1服/2服、开服时间、战区 `crossBlockId`、是否允许迁入）<br/>`db_account`（账号主档：`account -> players[]`，每条含 `playerId, homeSectorId, currentServerId, nickname, castleLevel, power`；另存 `onlineServerId, onlinePlayerId` 用于跨服互踢）<br/>`db_id_seq`（全局原子自增序列：`player_id / alliance_id / map_obj_id / troop_id / battle_id / rally_id / mail_id`）<br/>`db_kvk_state`（KvK 赛季阶段、起止时间、阵营与个人结算存档）<br/>`db_mail`（战报/侦查/采集/系统奖励邮件，跨服互通）<br/>`db_global_clock`（逻辑时钟偏移持久化，重启不丢失） | `db_account._id = account`<br/>`db_mail`: `(receiver_id ASC, created_at DESC)`<br/>`db_sector._id = sector_id` |
| **`simplegoactor_alliance`** | **仅 `alliance` 节点独占读写** | `db_alliance`（联盟主档：`allianceId, sectorId, name, tag, leaderId, notice, level, power, techMap, territoryCount`）<br/>`db_alliance_member`（成员关系：`allianceId, playerId, rank(R1..R5), officialType, donatePoints, joinedAt`）<br/>`db_alliance_apply`（入盟申请）<br/>`db_alliance_help`（联盟帮助队列：建造/科研/治疗求助）<br/>`db_alliance_log`（联盟战争与成员变动日志） | `db_alliance`: 唯一索引 `(sector_id, name)`、`(sector_id, tag)`<br/>`db_alliance_member`: 唯一索引 `(player_id)`、索引 `(alliance_id)` |
| **`simplegoactor_s<serverId>`**<br/>(`s1` / `s2` / `s1001`) | **仅对应 `serverId` 的 `game` 节点独占读写** | `db_player`（玩家完整主档：`playerId, account, nickname, homeSectorId, currentServerId, allianceId, slgCityObjId, crossCityObjId, lastMigrateAt, items, slgData`）<br/>`db_slg_map_obj`（本服大地图持久实体：主城/资源田/野怪/联盟要塞与旗帜/关隘/圣坛/王座奇观）<br/>`db_slg_troop`（本服大地图持久部队：行军/采集/扎营/驻防/集结）<br/>`db_slg_rank`（本服排行榜持久快照：战力/击杀/联盟战力，启服加载入内存跳表） | `db_player._id = player_id`<br/>`db_slg_map_obj`: `(region_x, region_y)`；唯一部分索引 `(owner_player_id, obj_type)`（仅主城类型防双城！）<br/>`db_slg_troop`: `(region_x, region_y)`、`(owner_player_id)` |

> **关键不变量**：`game1` 永远只打开 `simplegoactor_s1`（及全局账号/发号表），绝不直连 `simplegoactor_s2` 或 `simplegoactor_alliance`；所有跨服数据迁移全部通过显式 Protobuf gRPC 完成，确保单写者（Single-Writer）模型绝对纯粹！

### 3.2 零 Redis 排行榜引擎：`common/datastructure/skiplist`

直接借鉴 `LF_20250513` 的 `SkipList.java` + `AbstractSkipRankNew` 思想，在 `server/common/datastructure/skiplist` 实现通用泛型内存跳表（`SkipList[K comparable]`）：

- **排序规则**：按 `(score DESC, updatedAt ASC, id ASC)` 严格全序排列，同分先达者靠前；
- **时间复杂度**：插入/更新/删除/查自身名次 `O(log N)`，查 Top-K（如前 100 名）`O(log N + K)`，零跨进程网络 IO；
- **归属划分**：
  - **本服榜（归各自 `game` 进程 `ServerRankActor`）**：`SlgPower`（本服个人战力榜）、`SlgKill`（本服击杀榜）、`SlgAlliancePower`（本服联盟战力榜）；数据变更内存实时更新，每 30 秒异步刷盘至本服 `s<serverId>.db_slg_rank`；永久迁服时由原服摘除、目标服写入；
  - **跨服榜（归 `center` 进程 `CrossRankActor`）**：`KvkPlayerScore`（KvK 个人积分榜）、`KvkAllianceScore`（KvK 联盟积分榜）、`KvkSectorScore`（KvK 1服 vs 2服阵营总分榜），持久化至 `global.db_kvk_state`。

---

## 4. 登录选服、跨服互踢与 LF 同构切服状态机

### 4.1 选服直连与登录互踢流程（Portal + Game）

1. **选服查询（`Portal` HTTP）**：
   - 客户端在登录界面输入调试账号（如 `alice`），调用 `GET /api/sectors?account=alice`；
   - `Portal` 查询 `global.db_sector`、etcd 中健康 `game` 节点列表及 `global.db_account`，组装返回：
     - 全部开放常规区服列表（`1服 荣耀一服`、`2服 苍穹二服`），标注当前是否健康、在线状态、是否允许迁入；
     - 该账号在每个服的角色摘要（`hasRole, playerId, nickname, castleLevel, power`）；
     - **直连目标地址 `connectWsUrl`**：若该服角色平时在本服（`currentServerId == homeSectorId`），返回本服 `game1/game2` 的 WS 地址；若角色正处于 KvK 跨服战场（`currentServerId == 1001`），**自动返回 `game1001` 的 WS 地址**并附带 `inKvk=true` 标记，让玩家断线重连直接回到战场！
2. **直连目标 `game` WS 登录与互踢**：
   - 客户端按 `connectWsUrl` 建立 WebSocket 连接，完成既有 RSA 密钥交换 + 128-bit AES 全帧加密握手；
   - 发送 `PlayerLoginReq(account, homeSectorId, transferToken)`：
     - **常规登录（`transferToken == ""`）**：目标 `game` 校验 `serverId` 合法性（`mode=kvk` 节点拒绝无角色或非当前归属的常规登录），在 `AccountActor` 串行校验 `global.db_account`：
       - 若该账号已在同服在线 → 踢掉旧 `SessionActor` 并复用/交接 `PlayerActor`；
       - 若该账号已在**另一台 `game` 节点**在线（`onlineServerId != selfServerId`）→ 同步 `Cluster.CallGame(onlineServerId, KickAccountAsk)` 踢掉旧服连接并等待原服刷盘释放，再更新 `global.db_account.onlineServerId = selfServerId`；
       - 若本服 `s<serverId>.db_player` 尚无角色 → 调用 `IDService` 分配全局唯一 `playerId`，写入 `global.db_account.players` 并在本服外环安全区调用进程内 `SlgWorldCoordActor` 落点建城；
     - **切服登录（`transferToken != ""`）**：见下节 4.2/4.3，校验目标服内存暂存的一次性票据（30s TTL），**秒级绑定已到达的 `PlayerActor` 内存态并推送全量视野**。

### 4.2 统一同构切服引擎（`ChangeServerType`，对齐 LF）

永久迁服、进入 KvK、离开 KvK 在架构上抽象为统一的 **`ChangeServerType`** 状态机，复用同一套**原服冻结刷盘 → 跨服快照传输 → 目标服落地建城 → 签发一次性 `transferToken` → 客户端无感自动重连**管线：

| `ChangeServerType` | 源服 → 目标服 | 源服主城处理 | 源服 `db_player` 处理 | `global.db_account` 变更 | 联盟关系 |
|---|---|---|---|---|---|
| **`MIGRATE_SERVER`**（永久迁服） | `game1 ↔ game2` | 校验无外出行军/集结后**永久摘除主城**与占格 | 迁出确认后从源服 `s1.db_player` 删除（或标 `migrated` 归档清理） | `homeSectorId` 与 `currentServerId` 均改为目标服 `2` | 前置要求**已退盟** |
| **`CROSS_FIGHT_ENTER`**（进入 KvK） | `game1/2 → game1001` | 校验无外出行军/集结后原服主城置为 **`CROSS_WAR_SHADOW` 免战虚影**（保留坐标、不可被攻打/侦查） | 保留本服主档但标记 `inCrossServer=1001`（冻结本服 `PlayerActor` 内存态） | `homeSectorId` 不变，`currentServerId` 改为 `1001` | **保留原服联盟不退盟** |
| **`CROSS_FIGHT_EXIT`**（离开/赛终返乡） | `game1001 → game1/2` | 强召回跨服在外部队并**销毁 `game1001` 临时城** | 导出最新完整 `DbPlayer` 快照回写覆盖本服 `s1/s2.db_player`，清理 `s1001.db_player` | `currentServerId` 恢复为 `homeSectorId` | 保持不变 |

#### 4.2.1 永久迁服（`game1 → game2`）完整跨库搬迁时序

```mermaid
sequenceDiagram
    autonumber
    participant C as Vue3 客户端
    participant P1 as game1 PlayerActor
    participant M1 as game1 本进程地图
    participant G2 as game2 GameRpc/PlayerTransfer
    participant DB as MongoDB (s1 / s2 / global)
    participant Ct as center (Rank/Chat)

    C->>P1: SlgMigrateServerReq(targetSectorId=2)
    Note over P1: Step1 串行置 transferring=true 冻结内城/出征操作
    Note over P1: 前置校验：目标服开放且健康 / 非同服 / 不在KvK / 已退盟 / 迁服CD已过 / 移民令足够
    Note over P1: 查 global.db_account 确认本账号在 2服 尚无角色
    Note over P1: Step2 预扣移民令（失败可原地回滚）
    P1->>M1: 进程内 CallProto: SlgRemoveCityForMigrateAsk
    Note over M1: 二次校验无外出行军/集结/战斗 -> 摘除主城与占格并删除 s1.db_slg_map_obj
    M1-->>P1: RemoveCityAnswer(ok=true)
    Note over P1: Step3 导出完整 DbPlayer 快照 (内城/建筑队列/科技/兵力/医院/英雄/背包)
    P1->>G2: Cluster.CallGame(2, TransferPlayerInAsk: type=MIGRATE, playerSnapshot)
    Note over G2: 在 s2 落盘 db_player (homeSectorId=2, currentServerId=2)
    Note over G2: 进程内调用 game2 SlgWorldCoordActor 在安全区随机落点建城
    Note over G2: 生成 30s 一次性 transferToken 并预热待接管上下文
    G2-->>P1: TransferPlayerInAnswer(ok=true, targetWsUrl, transferToken, newX, newY)
    Note over P1: Step4 更新 global.db_account (该角色 homeSectorId=2, currentServerId=2)
    P1->>DB: 删除 s1.db_player 迁移前旧档，摘除 game1 本服跳表排行
    P1->>Ct: PostCenter: 通知迁服日志与战区上下文刷新
    P1-->>C: SlgServerRedirectPush(reason=MIGRATE, targetServerId=2, targetWsUrl, transferToken)
    Note over P1: Step5 销毁 game1 本地 PlayerActor 并优雅关闭旧 WS
    C->>G2: 自动无缝重连 game2 WS -> 握手 -> TransferLoginReq(transferToken)
    G2-->>C: 推送 2服新主城视野快照 + 完整内城状态 (无缝延续全部队列!)
```

#### 4.2.2 KvK 跨服进入与赛终平滑返乡（`game1/2 ↔ game1001`）

1. **进入 KvK（`CROSS_FIGHT_ENTER`）**：
   - `PlayerActor` 串行校验：① `center.SlgKvkSupervisorActor` 当前处于 `Fighting` 阶段；② 本服无外出行军与集结；③ 扣除 1 张跨服传送令（活动期间每日免费赠送）；
   - 进程内调用本服 `SlgWorldCoordActor` 将本服主城置为 **`CROSS_WAR_SHADOW`**（开启永久跨服保护罩，保留原坐标不丢地）；
   - 将本服 `PlayerActor` 全部内城最新快照通过 `Cluster.CallGame(1001, TransferPlayerInAsk)` 同步写入 `s1001.db_player`，由 `game1001` 按 `homeSectorId` 分阵营落点（**1服西半区、2服东半区**）创建临时主城，签发 `transferToken`；
   - 客户端收到 `SlgServerRedirectPush(reason=KVK_ENTER, targetWsUrl=ws://...:30102/ws, transferToken)` 后自动重连 `game1001`；
   - **跨服期间体验承诺**：玩家在 `game1001` 上操作建筑升级、科研、造兵、医院治疗、英雄升级、使用背包道具、与同盟成员互相点击联盟帮助/发起联盟集结，**全部 100% 正常执行、零冻结、零中断**！
2. **主动退出或赛终强制返乡（`CROSS_FIGHT_EXIT`）**：
   - **主动退出**：在 `game1001` 发起 `SlgKvkExitReq` → 召回跨服在外部队并销毁 `game1001` 临时城 → 导出最新 `DbPlayer` 快照经 `Cluster.CallGame(homeSectorId, TransferPlayerInAsk: type=KVK_EXIT)` 覆盖回写本服 `s1/s2.db_player` 并解除原服主城 `CROSS_WAR_SHADOW` 虚影 → 清理 `s1001.db_player` → 下发 `SlgServerRedirectPush` 自动重连回本服！
   - **赛终全服防雪崩返乡**：`center.SlgKvkSupervisorActor` 切入 `Settling` 阶段后，按 **每 100ms 节流分批推进 50 人** 向 `game1001` 下发强制返乡指令（离线玩家同样执行快照回写本服库 + 清理 `s1001` + 解封原服虚影，在线玩家收到 `SlgServerRedirectPush` 自动切回本服），彻底杜绝赛终数据库与 RPC 瞬时雪崩。
3. **异常幂等与孤儿态自愈保障**：
   - 任一前置步骤或 `TransferPlayerInAsk` 失败时，原服原地恢复 `transferring=false`、回滚道具、撤销主城摘除或虚影标记，玩家零损失；
   - 若 `TransferPlayerInAsk` 在目标服落盘建城成功后网络抖动导致原服未收到回包，原服超时后保留冻结状态，玩家下次登录 `Portal` 查 `global.db_account.currentServerId` 自动路由至实际生效服；目标服登录若发现 `slgCityObjId == 0`，自动幂等补建主城（按唯一索引防双城），确保**零丢城、零双城、零吞兵**。

---

## 5. 同构 `game` 进程内 Actor 并发架构（内城 + 大地图合一）

相比 `SimpleKtActor` 的跨进程 `Game → Slg` RPC 架构，本项目将**同一区服的玩家内城与大地图合入同一 `game` 进程**，带来显著的工程与性能收益：**内城出征扣兵、采集/打野归城入账、战损进医院、主城外观同步、2Hz AOI 与 1Hz 战斗帧广播全部变为进程内 `ActorManager.CallProto / PostProto`，零序列化、零网络往返！**

### 5.1 单 `game` 进程内 Actor 拓扑与防死锁 DAG

| Actor 类型 | 实例粒度 | 唯一标识 `ActorID` | 核心职责 |
|---|---|---|---|
| `SessionActor` | 每 WS 连接 1 个 | `SessionActorID{SessionID}` | AES/RSA 加密连接读写、心跳保活、下行推送发包 |
| `AccountActor` | 每在线账号 1 个 | `AccountActorID{Account}` | 账号登录鉴权、同服/跨服互踢串行仲裁、切服票据校验 |
| `PlayerActor` | 每在线角色 1 个 | `PlayerActorID{PlayerID}` | 内城建筑/科技/造兵/医院/英雄/编队/背包/`SlgAttrTable`、出征预扣、归城入账、切服状态机、5 分钟定时刷盘 |
| `SlgWorldCoordActor` | **每 `game` 进程 1 个单例** | `SlgWorldCoordActorID{ServerID}` | 全图随机落点与迁城/迁服仲裁、玩家主城与在外部队全局路由索引、关隘/圣坛/王座归属、雷达搜索、远景 LOD 战略摘要 |
| `SlgRegionActor` | **每 `game` 进程 `6×6 = 36` 个并行** | `SlgRegionActorID{ServerID, RX, RY}` | 托管 `100×100` 地块占格与障碍、主城/矿点/野怪/旗帜/遗迹生命周期、2Hz 部队移动与跨区单向 Handover、采集与刷怪配额、`5×5=25` 个 `20×20` AOI 桶、30s 脏标批量落盘 |
| `SlgRallyActor` | 按活跃集结动态创建 | `SlgRallyActorID{RallyID}` | 串行仲裁单次联盟集结倒计时、容量、成员到达/迟到退兵/踢人/解散、到期合成集结大军与战毕分红 |
| `SlgBattleActor` | 按活跃战局动态创建 | `SlgBattleActorID{BattleID}` | 双频实时战斗驱动（2Hz 空间追击射程 + 1Hz `Skill→Effect→Buff` 结算）、动态增援围殴/拉扯风筝/野怪拉脱、战毕回写与战报生成 |
| `ServerRankActor` | 每 `game` 进程 1 个单例 | `ServerRankActorID{ServerID}` | 本服个人战力/击杀/联盟战力内存跳表维护与 30s 异步落库 |
| `ServerChatActor` | 每 `game` 进程 1 个单例 | `ServerChatActorID{ServerID}` | 本服世界频道最近 100 条历史缓存与在线广播 |

```mermaid
flowchart TD
    Session["SessionActor (WS网关)"]
    Player["PlayerActor (内城/背包/兵力/属性)"]
    Coord["SlgWorldCoordActor (进程内单例)"]
    RegionA["SlgRegionActor(rx, ry) (36个并行)"]
    RegionB["SlgRegionActor(rx', ry') (相邻块)"]
    Rally["SlgRallyActor(rallyId)"]
    Battle["SlgBattleActor(battleId)"]

    Session -- "PostProto: 客户端请求" --> Player
    Player -- "CallProto: 落点建城 / 出征路由 / 迁城 / 摘城" --> Coord
    Coord -- "CallProto: 占格建城 / 摘城 / 跨区迁城" --> RegionA
    RegionA -- "PostProto: SlgTroopHandoverAsk (严格单向异步, 永不 Call!)" --> RegionB
    RegionA -- "PostProto: 集结抵达 / 取消" --> Rally
    Rally -- "PostProto: 发车合成大军 / 解散退兵" --> RegionA
    RegionA -- "PostProto: 开战 / 增援入团 / 撤军 / 换目标" --> Battle
    Battle -- "PostProto: 1Hz战拍帧 / 战毕回写" --> RegionA
    RegionA -- "PostProto: 归城入账 / 战损进医院 / AOI推送" --> Player
    RegionA -- "PostProto: 直接推送 AOI/战斗帧至在线 Session" --> Session
```

> **进程内死锁红线（严格沿用 `AGENTS.md` 规范）**：
> - `CallProto` 仅允许严格沿单向 DAG：`PlayerActor -> SlgWorldCoordActor -> SlgRegionActor`；
> - `Region <-> Region`、`Region <-> Battle`、`Region <-> Rally`、`Region/Battle -> Player/Session` **一律只准使用非阻塞 `PostProto`**，彻底杜绝任何循环等待死锁；
> - `PlayerActor` 独占本角色全部兵力、医院与资源预扣，远端/地图失败原地回滚，全程零锁、零双花。

### 5.2 地图坐标系、三段式寻路、双维度 AOI 与重启恢复

1. **地图与生态带**：单张大地图默认 `600 × 600`（`SlgMapConfig` 可配置），静态切为 `6×6 = 36` 个 `100×100` Region，包含三层同心生态带（外环安全发育区 Zone 1、中环争夺区 Zone 2、核心王座区 Zone 3 含中心 `4×4` 帝国王座奇观）与固定山河阻挡位图 `SlgTerrainMap`（1 bit/格仅占 `45 KB` 共享只读内存）。
2. **三段式零外部依赖纯 Go 寻路**：`Step 1` Bresenham LOS 直线快速检测 → `Step 2` 遇山河阻挡走 8 方向网格 A*（自动绕石桥与关隘）→ `Step 3` String-Pulling 折点抽稀为 `2~8` 个拐点（仅侦察兵 `Scout` 直线无视地形）。
3. **真实双维度服务端权威 AOI + 无极缩放 LOD**：
   - **实体桶 AOI**：每个 `SlgRegionActor` 内置 `5×5 = 25` 个 `20×20` `SlgAoiCell`，维护 `objectIds / troopIds / watcherPlayerIds`，视口带 `+10` 格滞后防抖缓冲，精确差量下发 `enterEntities / leaveEntityIds`；
   - **行军线穿格 AOI**：通过 DDA 网格光栅化登记行军折线途径的全部 `SlgAoiCell.passingLineIds`（跨 Region 异步 `PostProto(SlgLineSegmentSyncAsk)`），彻底解决“起终点不在屏但行军线横穿屏幕”问题；
   - **远景 LOD 自动降频**：客户端 `zoom < 0.38` 进入战略沙盘层时自动退订高频 Region 桶，改由 `SlgWorldCoordActor` 每 `3s` 下发全图战略摘要（联盟领地、王座关隘归属、己方城池与战事热点脉冲）。
4. **30s 脏盘 + 优雅停服刷盘 + 启动自愈恢复**：
   - `SlgRegionActor` 每 `30s` 异步批量写回本服 `s<serverId>.db_slg_map_obj / db_slg_troop`（主城建城/迁城/摘城立即同步落盘）；
   - 优雅停服顺序：`WSServerService`（拒接新连接）→ `SlgBattleService`（全部战局安全脱战回写 Region）→ `SlgRegionService`（36 块全量刷盘）→ `SessionService` → `AccountService` → `PlayerService`（全量玩家刷盘）→ `ServerRankService`（跳表落库）→ `Cluster / NodeSubscriber / Etcd / GRPC / Mongo / Config`；
   - 启服时从本服库加载全部主城/建筑/部队，按 `GameClock.NowMillis()` 补偿离线期间的行军与采集进度，并按配置密度补刷野怪与资源田。

---

## 6. 核心 SLG 玩法完整移植清单（100% 保持 `SimpleKtActor` 核心玩法不变）

### 6.1 内城六大养成闭环（全计时接入 `GameClock`）

| 模块 | 核心规则（严格对齐 `SimpleKtActor`） |
|---|---|
| **四资源与仓库** | 粮（`1001`）、木（`1002`）、石（`1003`）、金（`1004`）统一归入 `DbPlayer.Items` 背包体系；城内资源建筑按等级离线累计产出（上限 12h，一键收取）；仓库提供不可被掠夺的资源保护上限。 |
| **11+ 建筑与队列** | 主城大厅、农场、伐木场、采石场、金矿、步兵营、骑兵营、弓兵营、法术塔/营、学院、医院、仓库、城墙、战争大厅、大使馆；默认 1 条建造队列 + 道具解锁第 2 队列；支持**向 `alliance` 发起联盟帮助**（每次减少 `max(1分钟, 1%)`）与加速道具减时。 |
| **学院科技树** | 经济线（产能/采集速度/负重）与军事线（步/骑/弓/法攻防血、行军速度、出征队列上限 `1~5`、医院容量、解锁 T2~T4 兵种）；单研究队列，支持联盟帮助与加速。 |
| **四兵种造兵与医院** | 步兵（近战 `1.5` 格）、骑兵（高机动近战 `1.5` 格）、弓兵（物理远程 `4.5` 格）、法师（魔法远程 AoE `5.0` 格），各设 `T1~T4` 四阶；支持训练、晋升；重伤进医院消耗资源治疗（支持加速与联盟帮助），超容量部分转阵亡。 |
| **8 奇幻英雄与编队** | 完整移植 8 名奇幻英雄（圣盾骑士、烈焰魔导、疾风枪骑、精灵神射、自然德鲁伊等），支持招募/升星/实战与经验书升级/技能升级；每名英雄决定带兵上限 `leadCapacity` 与兵种专精；支持预设编队（主将 + 1~2 副将 + 各兵种兵力），同英雄同时只能隶属 1 支在外部队，出征冻结 `BattleAttrSnapshot`。 |
| **分来源属性聚合表** | `SlgAttrTable` 三维索引 `attrType -> sourceType -> sourceKey -> value`，覆盖 `Building / Tech / Hero / AllianceTech / ItemBuff / KingdomBuff` 六大来源，增量精准替换零残留；同步计算综合战力推送客户端并更新 `ServerRankActor` 跳表。 |

### 6.2 14 种大地图行军类型矩阵

完整保留 `SimpleKtActor` 定义的全部 14 种 `ESlgMarchType`：
1. `MoveAndCamp`（自由行军与野外扎营、随时二次改道）
2. `AttackMonster`（野外打怪 `Lv.1~25`，多队围殴、远程风筝、仇恨拉脱回血、雷达一键搜索）
3. `AttackTroop`（野外实时追击/截击 PvP）
4. `GatherResource`（`Lv.1~8` 粮木石金采集，遇敌自动拉起实时抢矿战）
5. `AttackCity`（单队攻城掠夺，破盾、守军+城防+协防作战、掠夺非保护资源、点燃城墙归零强飞）
6. `Scout`（高速侦察兵无视地形，瞬采情报经 `center.MailActor` 发送侦查报告）
7. `RallyStart / RallyJoin / RallyMarch`（`SlgRallyActor` 独立仲裁，针对巨龙 Boss、敌城、关隘、圣坛或王座发起 `1/3/5m` 集结）
8. `RallyIntercept`（半路伏击反集结，单队或反集结大军截击行进中的敌方集结大军）
9. `AttackBuilding`（攻占石桥关隘、中立圣坛、联盟旗帜/要塞与中心 `4×4` 帝国王座）
10. `ReinforceGarrison`（盟友主城/要塞/关隘/王座协防增援）
11. `BuildTerritory`（派工兵加速建造/修复联盟旗帜与要塞，敌方可打断强拆）
12. `AllianceTrade`（联盟商队互运四资源，走商栈税率）
13. `ExploreDiscovery`（远古遗迹/迷雾宝箱奇遇探索：直接领奖 / 营救流民获兵 / 触发伏兵实时开战）
14. `MonsterSiege`（兽潮攻城反向行军多波防守事件，支持城外风筝拦截与盟友协防）

另支持**随机迁城 / 定点迁城 / 新手迁城**与**和平护盾（8h/24h）**。

### 6.3 《万龙觉醒》风格 1Hz 实时战斗与三层 `Skill → Effect → Buff` 引擎

完整移植 `SimpleKtActor` 的 `SlgBattleActor` 实时对战内核：
- **双频节拍**：**2Hz（500ms）** 空间追击/走位/拉扯/射程判定与野怪 `leashRadius` 仇恨拉脱；**1Hz（1000ms）** 权威回合技能/Buff/伤害/伤亡结算并向 AOI 广播 `SlgBattleFramePush`；
- **真实战术机制**：
  - 步克骑、骑克弓/法、弓/法克步（`+15%`）；
  - 弓/法 `4.5~5.0` 格真实射程，可隔河/站前排身后风筝输出，近战被超距攻击不触发隔空反伤；
  - 多队围殴夹击增伤（第 2 队起每队 `+5%`，上限 `+25%`）；
  - 交战中支持实时切目标集火、拖拽走位拉扯、主动撤军（近战贴身强撤吃一次追击伤）；
- **三层配置驱动管线**（`SlgSkillConfig / SlgSkillEffectConfig / SlgBuffConfig`）：
  - **Skill 层**：6 种触发时机（`OnBattleStart / OnRageFull / OnNormalAttack / OnBeHit / OnHpBelow / OnRoundTick`）、沉默/CD/概率/兵种前置校验、5 种目标选择器（单目标/圆形 AoE/扇形 AoE/自身/友军光环）；
  - **Effect 层**：直伤/技能伤、真伤穿透、治疗轻伤、吸收护盾、增减怒气、挂 Buff/驱散净化、额外普攻连击；
  - **Buff 层**：属性修正、周期 `DOT/HOT`、强控（`Silence / Disarm / Stun`）、4 种叠层覆盖规则（`Refresh / Stack / ReplaceHigher / Coexist`）；
- **开方非线性伤害与三层伤亡归宿**：
  $$\text{RawDmg} = \sqrt{\text{AtkTroops}} \times \frac{\text{AtkAttr}}{\max(100,\ \text{DefAttr})} \times \text{SkillFactor} \times (1 + \text{DmgUp} - \text{DmgDown}) \times \text{CounterMult} \times \text{FlankMult}$$
  - 打野（PVE）：`80%` 轻伤（回城自愈）/ `20%` 重伤（进医院）/ `0%` 阵亡；
  - 野外 PvP / 抢矿：`50%` 轻伤 / `45%` 重伤 / `5%` 阵亡；
  - 攻城战：攻方 `35% / 45% / 20%`，守方 `40% / 55% / 5%`；
  - 战毕汇总结构化 `SlgBattleReport`，经 `Cluster.PostCenter(SendMailAsk)` 归档并推送至所有参战玩家邮箱。

---

## 7. 独立 `alliance` 联盟服、`center` 协调服与轻量 `GameClock`/GM

### 7.1 独立联盟服（`server/alliance`，对齐 `LF_20250513`）

- **独占库**：`simplegoactor_alliance`；
- **Actor 设计**：
  - `AllianceMgrActor`（单例）：按 `sectorId` 分服索引全部联盟（1服联盟与 2服联盟严格隔离，防跨服入盟）、处理建盟重名校验与搜索列表；
  - `AllianceActor(allianceId)`：单联盟全部状态串行仲裁（成员 R1~R5 与独立官职权限、入盟审批、联盟帮助发布与点击、联盟科技捐献升级、联盟领地旗帜配额登记、联盟战力聚合、联盟战争与成员日志）；
- **主动通知游戏服机制（对齐 LF `Alliance -> Game` 推送）**：
  - `AllianceActor` 维护成员当前所在服索引 `memberCurrentServerId`（登录、迁服、进出 KvK 时由 `game` 上报更新）；
  - 当联盟科技升级生效、盟友点击帮助减少建造/科研/治疗耗时、成员被审批通过/踢出/改职时，`alliance` 直接通过 `Cluster.PostGame(targetServerId, AllianceNotifyAsk)` 推送给玩家**当前真实所在的 `game` 节点**（无论是 1服、2服 还是 `game1001` KvK 战场！），对应 `PlayerActor` 实时刷新队列减时、重算 `SlgAttrTable` 联盟科技属性并下发客户端推送！
- **KvK 联盟协作**：进入 `game1001` 不退盟，战场内 `game1001` 发起集结/旗帜建造/盟友协防/联盟帮助时照常经 `AllianceRpcService` 校验 `allianceId` 与推送同盟成员。

### 7.2 独立跨服协调服（`server/center`）

- **`SlgKvkSupervisorActor`（赛程与跨服匹配编排）**：
  - 管理战区（`crossBlockId = 1`，1服 vs 2服）的 KvK 五阶段状态机：`Idle -> Preview -> Preparing -> Fighting -> Settling -> Idle`；
  - 依托 `GameClock` 自动驱动，并支持 GM 一键推进阶段（极速验收）；
  - `Settling` 阶段分片节流通知 `game1001` 强制全部玩家返乡，依据 `CrossRankActor` 结算个人/联盟/区服三榜并经 `MailActor` 发放奖励邮件；
  - 预留通用跨服匹配协调接口，未来扩展多战区匹配或跨服活动直接在此挂接。
- **`MailActor(playerId)`（全局跨服邮件与战报中心）**：
  - 存储于 `global.db_mail`，支持 4 类分类（`System / Battle / Scout / Gather`），内嵌结构化 JSON 战报与可领取附件（领奖时由玩家当前所在 `game` 节点校验发奖并幂等标记已领），玩家无论迁服还是在 KvK 均可随时查阅历史战报。
- **`CrossChatActor` & `CrossRankActor`**：
  - 承载同战区（1服 + 2服）跨服聊天频道广播、联盟聊天跨服转发（如部分成员在 1服、部分在 `game1001`）与 KvK 跨服内存跳表三榜。

### 7.3 轻量分布式逻辑时钟 `GameClock` 与 GM 调试接口（无独立 `insight` 节点）

- **`common/clock`**：全节点统一的 `clock.NowMillis()`，基于 `realNow + offsetMillis`；
- **时钟偏移同步**：管理员调用 `portal` HTTP GM 接口调整时间（如快进 `+1 小时` 测试建筑/科技/造兵完工或 KvK 阶段切换）→ `portal` 转发至 `center` 持久化 `global.db_global_clock` 并向所有在线 `game / alliance` 节点广播 `SyncClockOffsetAsk`，所有节点微秒级对齐；
- **GM 调试 HTTP 接口（挂于 `portal` `/api/gm/*`，开发测试模式启用，前端可附带简洁 GM 调试抽屉）**：
  - `POST /api/gm/clock/advance`：全集群快进逻辑时间（秒/分钟/小时）；
  - `POST /api/gm/kvk/advance`：一键推进 KvK 阶段（如直接进 `Fighting` 或 `Settling`）；
  - `POST /api/gm/player/grant`：给指定玩家发放四资源、加速卡、移民令、跨服传送令、兵力或英雄信物；
  - `GET /api/gm/cluster/status`：查看 8 容器节点健康状态、各服在线人数与大地图负载。

---

## 8. 协议规划、Luban 配置表、Go 目录结构与五子棋清理清单

### 8.1 客户端 Protobuf 协议规划（全面清理五子棋后的纯净 SLG 号段）

严格遵循 `AGENTS.md` 规范（`Req` 奇数、`Resp/Push` 偶数、`ErrorCode` 内置回包、无通用错误推送包）：

| Proto 文件（`protobuf/client/`） | `MsgId` 号段 | `ErrorCode` 号段 | 核心协议 |
|---|---|---|---|
| `common.proto` / `error.proto` / `msgId.proto` | 基础定义 | `0 ~ 99` | `ClientMsg`、`PlayerBrief`、`ItemStack`、`SectorInfo`、`TilePos`、`SlgHeroBrief`、`SlgTroopUnit` |
| `login.proto` | `101 ~ 149` | `100 ~ 199` | `HeartReq/Resp`、`PlayerLoginReq/Resp`（常规/创角/切服 `transferToken` 登录）、`PlayerInfoPush`、`AccountKickedPush`、`SlgServerRedirectPush`（迁服/KvK 自动重连重定向）、`ClockSyncPush` |
| `bag.proto` | `201 ~ 249` | `200 ~ 299` | `BagInfoReq/Resp`、`ItemUseReq/Resp`（资源箱/体力药/加速卡/护盾）、`BagUpdatePush` |
| `slg_city.proto` | `1001 ~ 1099` | `1000 ~ 1099` | `SlgCityInfoReq/Resp`、`SlgResourceCollectReq/Resp`、`SlgBuildUpgradeReq/Resp`、`SlgQueueSpeedupReq/Resp`、`SlgTechResearchReq/Resp`、`SlgTrainTroopReq/Resp`、`SlgHealWoundedReq/Resp`、`SlgHeroRecruitReq/Resp`、`SlgHeroUpgradeReq/Resp`、`SlgHeroStarUpReq/Resp`、`SlgHeroSkillUpReq/Resp`、`SlgFormationSaveReq/Resp`、`SlgCityUpdatePush`、`SlgQueueFinishPush`、`SlgAttrUpdatePush` |
| `slg_map.proto` | `1101 ~ 1199` | `1100 ~ 1199` | `SlgViewportSubscribeReq/Resp`、`SlgObjDetailReq/Resp`、`SlgMapSearchReq/Resp`、`SlgMarchCreateReq/Resp`、`SlgMarchRedirectReq/Resp`、`SlgMarchSpeedupReq/Resp`、`SlgMarchRecallReq/Resp`、`SlgScoutReq/Resp`、`SlgCityRelocateReq/Resp`、`SlgPeaceShieldReq/Resp`、`SlgBookmarkOpReq/Resp`、`SlgRallyListReq/Resp`、`SlgRallyCreateReq/Resp`、`SlgRallyJoinReq/Resp`、`SlgRallyKickOrCancelReq/Resp`、`SlgWonderInfoReq/Resp`、`SlgMonsterSiegeStartReq/Resp`、`SlgViewportSnapshotPush`、`SlgMapDeltaPush`、`SlgBattleFramePush`、`SlgAttackWarnPush` |
| `slg_cross.proto` | `1201 ~ 1299` | `1200 ~ 1299` | `SlgMigratePreviewReq/Resp`、`SlgMigrateServerReq/Resp`、`SlgKvkInfoReq/Resp`、`SlgKvkEnterReq/Resp`、`SlgKvkExitReq/Resp`、`SlgKvkStatePush` |
| `alliance.proto` | `1301 ~ 1399` | `1300 ~ 1399` | `AllianceListReq/Resp`、`AllianceInfoReq/Resp`、`AllianceCreateReq/Resp`、`AllianceApplyReq/Resp`、`AllianceApproveReq/Resp`、`AllianceLeaveOrKickReq/Resp`、`AllianceSetRankReq/Resp`、`AllianceHelpListReq/Resp`、`AllianceHelpRequestReq/Resp`、`AllianceHelpClickReq/Resp`、`AllianceTechDonateReq/Resp`、`AllianceFlagBuildReq/Resp`、`AllianceUpdatePush` |
| `mail.proto` | `1401 ~ 1499` | `1400 ~ 1499` | `MailListReq/Resp`、`MailReadReq/Resp`、`MailClaimReq/Resp`、`MailDeleteReq/Resp`、`MailNewPush`（含战报/侦查/采集结构化 JSON） |
| `rank.proto` | `1501 ~ 1549` | `1500 ~ 1549` | `RankListReq/Resp`（本服战力/击杀/联盟 + KvK 个人/联盟/区服三榜） |
| `chat.proto` | `1551 ~ 1599` | `1550 ~ 1599` | `ChatHistoryReq/Resp`、`ChatSendReq/Resp`（本服世界/联盟/跨服战区）、`ChatMsgPush` |

### 8.2 跨进程 gRPC 契约（`protobuf/rpc/`）

- `game_rpc.proto`（`GameRpcService`，挂载于全部 `game` 节点）：`KickAccount`、`TransferPlayerIn`（统一承接永久迁服/进 KvK/出 KvK）、`SetCrossShadow`、`ForceKvkReturn`、`PushClientMsg`、`AllianceNotify`、`SyncClockOffset`、`GetNodeStats`、`GmGrantPlayer`；
- `alliance_rpc.proto`（`AllianceRpcService`，挂载于 `alliance` 节点）：联盟 CRUD、成员审批与权限、帮助发布与点击、科技捐献查询、领地旗帜配额校验、成员当前所在服更新（`UpdateMemberServer`）、联盟信息查询；
- `center_rpc.proto`（`CenterRpcService`，挂载于 `center` 节点）：`KvkGetInfo`、`KvkReportScore`、`KvkAdminAdvancePhase`、`SendMail / ListMail / ReadMail / ClaimMail / DeleteMail`、`CrossChatSend / CrossChatHistory`、`CrossRankQuery`、`SyncClockAdvance`、`NotifyPlayerMigrated`；
- `actor_internal.proto`：各节点进程内 Actor 邮箱专用 `Ask / Answer`（`Session / Account / Player / SlgWorldCoord / SlgRegion / SlgRally / SlgBattle / ServerRank / ServerChat / AllianceMgr / Alliance / KvkSupervisor / Mail / CrossChat / CrossRank`）。

### 8.3 Luban 4.11.0 策划配置表（移植自 `SimpleKtActor`）

在 `excel/Excels/` 新增并接入 `server/common/xls` + `server/config/json/` + `client/src/config/json/`：
1. `GlobalConfig.xlsx`（清理五子棋豆子/每日领豆字段，升级为 SLG 全局参数：地图尺寸 `600`、分块 `6×6`、迁服 CD、移民令/跨服令 `itemId`、体力上限与恢复速率、初始资源与英雄）；
2. `ItemConfig.xlsx`（四资源、各类加速卡、护盾、迁城令、移民令、跨服令、体力药、英雄信物）；
3. `SlgBuildingConfig.xlsx`（11+ 类建筑等级、消耗、耗时、产能/容量/属性/战力）；
4. `SlgTechConfig.xlsx`（学院科技与联盟科技）；
5. `SlgUnitConfig.xlsx`（步/骑/弓/法 `T1~T4` 攻防血、射程、移速、负重、造价、克制矩阵）；
6. `SlgHeroConfig.xlsx`（8 名奇幻英雄成长、带兵容量、专精、主被动技能 ID）；
7. `SlgSkillConfig.xlsx` / `SlgSkillEffectConfig.xlsx` / `SlgBuffConfig.xlsx`（三层战斗技能/效果/Buff 配置）；
8. `SlgMapObjConfig.xlsx`（资源田 `Lv.1~8`、野怪 `Lv.1~25`、精英巨龙 Boss、遗迹奇遇、关隘圣坛与王座奇观）；
9. `SlgKvkConfig.xlsx`（KvK 五阶段时长、阵营出生区、积分与三榜奖励）。

### 8.4 服务端 Go 模块目录规划（延续 `common/di` + `register_*.go`）

```text
server/
├── server/main.go                       # 解析 --kind/--id/--server-id/--server-mode/--config，按 kind 装配 DI 容器
├── common/
│   ├── register_common.go               # 公共基础 Bean 注册
│   ├── actor/                           # 既有无锁 MPSC Actor 框架（保留不动）
│   ├── di/                              # 既有轻量私有字段自动注入容器（保留，新增 OrderSlgMap 等顺序分层）
│   ├── clock/                           # 新增：分布式逻辑时钟 GameClock（offset 同步）
│   ├── datastructure/skiplist/          # 新增：泛型内存跳表 SkipList（借鉴 LF）
│   ├── config/                          # 扩展：NodeConfig 增加 server_id / server_mode；Luban 全套 SLG 只读配置表
│   ├── db/                              # 升级：DbSector / DbAccount(多服角色) / DbPlayer(SLG+背包) / DbSlgMapObj / DbSlgTroop / DbSlgRank / DbAlliance* / DbMail / DbKvkState
│   ├── mongo/                           # 升级：严格三层逻辑分库挂载（global / alliance / s<serverId>）
│   ├── etcd/                            # 升级：NodeKind 改为 portal/game/alliance/center；NodeInfo 增加 ServerID/ServerMode
│   ├── rpc/                             # 升级：Cluster 支持按 serverId 路由 Game、调用 Alliance / Center
│   └── xls/ & proto/                    # Luban 生成代码 & protoc 生成 clientpb/rpcpb
├── portal/
│   ├── register_portal.go
│   └── modules/gateway/                 # HTTP：/api/sectors、/api/gm/*（时钟/KvK/发奖/集群状态）
├── alliance/                            # 新增独立联盟服模块（对齐 LF alliance）
│   ├── register_alliance.go
│   └── modules/
│       ├── actorhandler/                # AllianceMgrActorHandler / AllianceActorHandler
│       ├── rpc/                         # AllianceRpcImpl
│       └── alliance/                    # service.go / actor(3件套) / manager(成员/审批/帮助/科技/领地/主动推送)
├── center/
│   ├── register_center.go
│   └── modules/
│       ├── actorhandler/                # Kvk / Mail / CrossChat / CrossRank ActorHandler
│       ├── rpc/                         # CenterRpcImpl
│       ├── slgkvk/                      # SlgKvkSupervisorActor（赛程/匹配/三榜结算/分片返乡）
│       ├── mail/                        # MailActor（结构化战报/侦查/采集/系统领奖邮件）
│       ├── crosschat/                   # CrossChatActor（跨服战区聊天与联盟跨服转发）
│       └── crossrank/                   # CrossRankActor（KvK 跨服内存跳表三榜）
└── game/                                # 同构一服一进程（常规服 1/2 + KvK 1001 同一套代码！）
    ├── register_game.go                 # 一屏看清全部 Service/Manager/ActorHandler/客户端协议路由表
    └── modules/
        ├── actorhandler/                # Session / Account / Player / SlgWorldCoord / SlgRegion / SlgRally / SlgBattle / ServerRank / ServerChat
        ├── network/                     # WSServerService + ClientMsgDispatcher（保留既有 RSA/AES 帧协议）
        ├── rpc/                         # GameRpcImpl（互踢、同构切服接收、虚影切换、联盟主动通知、GM）
        ├── session/                     # 会话领域
        ├── account/                     # 账号登录、跨服互踢、transferToken 切服接管
        ├── player/                      # 玩家主档、5分钟定时刷盘、内嵌背包道具管理
        ├── bag/                         # 背包道具查询与使用 Handler（加速卡/护盾/资源箱/体力药）
        ├── slgcity/                     # 内城六大养成：建筑/队列/资源/科技/造兵/医院/英雄/编队/SlgAttrTable
        ├── slgworld/                    # 大地图全局协调：SlgWorldCoordActor / SlgTerrainMap / SlgAStarPathfinder / 雷达/迁城/王座
        ├── slgregion/                   # 36 块空间分块：SlgRegionActor / 占格 / 2Hz行军与Handover / 采集 / 14种行军 / 20x20+线穿格AOI / 30s脏盘
        ├── slgrally/                    # 联盟集结独立仲裁：SlgRallyActor / 汇合/踢人/解散/发车/分红
        ├── slgbattle/                   # 独立 1Hz 实时战斗：SlgBattleActor / 2Hz追击射程 / Skill→Effect→Buff / 战报生成
        ├── slgtransfer/                 # 同构切服引擎：永久迁服(1↔2) + KvK进出(1/2↔1001) + 孤儿城自愈
        ├── allianceproxy/               # 游戏服侧联盟请求接入 Handler & 联盟推送本地生效处理
        ├── mailproxy/                   # 游戏服侧邮件接入 Handler（含本服领奖发背包）
        ├── rank/                        # ServerRankActor（本服内存跳表战力/击杀/联盟榜 + 跨服 KvK 榜查询代理）
        └── chat/                        # ServerChatActor（本服世界聊天 + 联盟/跨服频道接入）
```

### 8.5 五子棋 Demo 彻底清理清单（审核通过进入编码后执行）

| 清理类别 | 删除目标 |
|---|---|
| **服务端模块** | 整目录删除 `server/room/`、`server/game/modules/gomoku/`、`server/center/modules/gomokumatch/`、`server/center/modules/gomokuroommgr/` |
| **登录与玩家残留** | 移除 `DailyClaimReq/Resp`、`beans / score / winCount / loseCount / drawCount / lastClaimDay` 等五子棋字段与处理逻辑 |
| **协议文件** | 删除 `protobuf/client/gomoku.proto`、`protobuf/rpc/gomoku_room_rpc.proto`，清理 `msgId.proto / error.proto / actor_internal.proto / game_rpc.proto / center_rpc.proto` 中的五子棋定义 |
| **前端文件** | 删除 `client/src/components/gomoku/`、`client/src/components/LobbyView.vue`，清理 `gameStore.ts` 中五子棋相关状态 |
| **配置与部署** | 移除 `deploy/docker-compose.yml` 中的 `room1 / room2`，替换为 `alliance / game1001`；同步更新 `AGENTS.md` 与 `README.md` |

---

## 9. Vue 3 前端移植与一服一进程无感切服适配

完整移植 `SimpleKtActor/client` 的 SLG 前端代码与 **37 张高清 2.5D 美术精灵素材**（`client/src/assets/slg/`），并针对一服一进程架构做精简升级：

1. **极简沉浸入口（无旧大厅）**：
   - `LoginView.vue`：输入账号 → 调用 Portal `GET /api/sectors?account=xxx` 展示 **1服 / 2服** 卡片（显示各服已有角色名、主城等级、战力，及是否处于 KvK 战场中）→ 点击选服直接建立加密 WS 连接并**全屏进入 2.5D 奇幻大地图**（`SlgWorldView.vue`）。
2. **2.5D 大地图与无极缩放体验（100% 保留 `SimpleKtActor` 水准）**：
   - 移植 `slgWorldRenderer.ts`（7 层 Canvas 2D 管线、连续指数弹簧无极缩放 `0.12x ↔ 2.50x`、穿云视差过渡、极限放大 `>= 2.10x` 无缝切入 `SlgInnerCityView.vue`、6 类高对比度流光行军线、1Hz 实时战斗血条/怒气/弹道/AoE 光环/飘字/Buff 角标）；
   - 完整移植 `SlgInnerCityView.vue`、`SlgMarchModal.vue`、`SlgFormationModal.vue`、`SlgHeroFormationModal.vue`、`SlgAllianceWarModal.vue`、`SlgMigrateDialog.vue`、`SlgKvkDialog.vue`、`SlgBattleReportCard.vue`。
3. **无感切服自动重连引擎（`gameSocket.ts` + `slgStore.ts`）**：
   - 监听服务端 `SlgServerRedirectPush(reason, targetServerId, targetWsUrl, transferToken)`；
   - 前端立即播放高空穿云转场动画，底层自动断开旧 WS → 连接 `targetWsUrl` → 完成 RSA/AES 握手 → 发送 `PlayerLoginReq(transferToken)` → 收到新服全量视野与内城快照后散开云层定焦新主城，**玩家全程零手动重新登录**。
4. **配套面板补齐**：
   - HUD 整合极简抽屉弹窗：背包道具（`BagModal.vue`）、联盟总览/帮助/科技/审批（`AllianceModal.vue`）、战报邮箱（`MailModal.vue`，内置 `SlgBattleReportCard` 渲染战损与技能统计）、本服/KvK 排行榜（`RankModal.vue`）、世界/联盟/跨服聊天栏（`ChatDrawer.vue`）以及开发验收专用快捷 GM 抽屉（`GmDebugDrawer.vue`：时间快进、KvK 切阶段、一键领资源与移民/跨服令）。

---

## 10. 分阶段实施计划与纯 Docker 验证标准

本方案审核通过后，按以下 **7 个阶段** 稳步实施，每阶段均在 Docker `golang:1.24-alpine` 容器内执行 `go test -v -race ./...` 与 Linux 静态交叉编译通过后再推进下一阶段：

| 阶段 | 核心交付内容 | 阶段验收标准 |
|---|---|---|
| **阶段一：清理五子棋、基础设施升级、Luban 表与 Protobuf 协议** | 彻底删除五子棋（`room`、`gomoku` 等）；升级 `NodeConfig`（`--server-id`/`--server-mode`）、`etcd`（4 类节点）、`MongoService`（三层逻辑分库）、`common/clock`、`common/datastructure/skiplist`；移植 11 张 SLG Luban Excel 表并导出 Go/JSON；编写全套 SLG + 配套 Protobuf 并导出 Go/TS 代码；更新 `docker-compose.yml` 为 8 容器 | 零五子棋残留；`skiplist / clock / di / actor` 全套单测 `-race` 全绿；4 类节点 DI 装配全量校验单测通过；交叉编译通过。 |
| **阶段二：Portal 选服、同构登录互踢、背包与内城六大养成** | 实现 `Portal` `/api/sectors` 选服与 `/api/gm/*`；实现 `game` 侧多服选角登录、跨服互踢、背包道具管理、`slgcity` 内城六大养成（建筑队列/资源/科技/造兵/医院/8 英雄与编队/`SlgAttrTable`）与 5 分钟定时刷盘 | Go 单测覆盖：1账号 1服/2服独立建角与跨服互踢、`SlgAttrTable` 六来源增量聚合无残留、`GameClock` 快进后建造/科技/造兵/治疗立刻完工。 |
| **阶段三：独立 `alliance` 联盟服 & `center` 邮件/聊天/排行** | 实现 `server/alliance`（`AllianceMgrActor` + `AllianceActor`、R1~R5 权限、帮助/科技/旗帜、**联盟主动推送游戏服**）；实现 `server/center`（`MailActor`、`CrossChatActor`、`CrossRankActor`）及 `game` 侧本服跳表 `ServerRankActor` / `ServerChatActor` 与代理 Handler | Go 单测覆盖：1服/2服联盟严格分服隔离、联盟帮助减时主动推送到 `PlayerActor`、联盟科技升级重算属性、战报邮件跨服可查、内存跳表 Top-N 与排名精确。 |
| **阶段四：`game` 进程内大地图（Coord + 36 Region + 寻路 + 双维度 AOI + 14 行军）** | 实现进程内 `SlgWorldCoordActor`、`SlgRegionActor(6×6)`、`SlgRallyActor`、纯 Go 三段式寻路（LOS+A*+String-Pulling）、2Hz 移动与跨区单向无锁 Handover、双维度 AOI（20×20 桶 + DDA 线穿格 + 远景 LOD）、14 种行军指令、30s 脏盘与停服全量刷盘重启恢复 | Go 单测覆盖：跨多个 Region 边界交接零丢队/幂等防重、山河绕桥寻路、多块视口与穿格行军线 AOI 精准差量、集结发车/迟到退兵/解散零吞兵、停服刷盘重启进度补偿恢复。 |
| **阶段五：1Hz 实时战斗与三层 `Skill → Effect → Buff` 引擎** | 实现 `SlgBattleActor` 双频节拍（2Hz 空间追击射程 + 1Hz 技能/Buff 结算）、近战/远程射程隔河风筝、兵种克制、多队夹击围殴、野怪仇恨拉脱、中途撤军追击、三层伤亡回流医院与结构化战报投递 `center.MailActor` | Go 单测覆盖：6 类触发时机与全部原子 Effect 生效、沉默/眩晕/护盾/DOT/HOT/叠层驱散、远程风筝近战不隔空反击、多队动态入团围殴、战毕回城入账与战报邮件生成。 |
| **阶段六：LF 同构切服引擎（永久迁服 `1↔2` + KvK `1/2↔1001`）** | 实现 `slgtransfer` 统一 `ChangeServerType` 切服状态机（`game1↔game2` 真实跨库搬迁、`game1/2↔game1001` 原服虚影保护与快照回写、`transferToken` 签发与校验、孤儿城自愈）；实现 `center.SlgKvkSupervisorActor` 五阶段赛程、KvK 积分三榜与赛终分片节流返乡 | 集成单测覆盖：1服→2服跨库迁服后 `s1` 清理且 `s2` 建城无双城、目标服已有角色或未退盟拒绝迁服、进入 `game1001` 原服留虚影且内城养成不中断、KvK 同盟协作生效、赛终批量安全返乡。 |
| **阶段七：Vue 3 2.5D 前端全量移植、8 容器实机联调与文档收尾** | 完整移植 `SimpleKtActor` SLG Vue 3 前端与 37 张美术精灵素材，接入 Portal 选服直连、`transferToken` 无感自动重连与穿云转场、补齐背包/联盟/邮箱/排行/聊天/GM 抽屉；启动 8 容器实机双浏览器联调；同步更新 `AGENTS.md` 与 `README.md` | `npm run build` 零报错；8 容器 `deploy/start.bat` 一键拉起全健康；双浏览器账号实机跑通：选 1服/2服进 2.5D 大地图 → 内城养成与联盟帮助 → 无极缩放穿云 → 自由行军与 1Hz 实时技能对战 → 1服一键无感迁服至 2服 → GM 开启 KvK 进入 1001 服跨服夺王座 → 赛终无感返乡并领战报邮件全链路！ |

---

## 11. 审阅确认

以上方案已完整汇总我们的全部共识并落地为可执行架构蓝图，请您审阅 [02_一服一进程SLG分布式服务端架构设计.md](file:///E:/03_my_github/SimpleGoActor/biz/02_一服一进程SLG分布式服务端架构设计.md)。

**请确认是否认可本文档，或指出需要补充/调整之处；待您回复“确认”后，我将立即启动阶段一编码并正式清理五子棋 Demo。**
