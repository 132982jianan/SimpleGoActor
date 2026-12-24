# SimpleGoActor 一服一进程 SLG 分布式游戏项目架构与开发规范（AGENTS.md）

本文档记录 `SimpleGoActor` 的完整架构规范、一服一进程 SLG 拓扑、组合式 Go Actor 并发模型、三层严格逻辑分库、通信协议、目录规范与纯 Docker 编译部署方案。**所有后续编码与迭代必须严格遵循本规范。**

> **项目定位**：融合上线 SLG 项目 `LF_20250513` 的**一服一进程（内城+大地图合一）、独立联盟服、同构跨服切换与内存跳表排行**设计，以及 `SimpleKtActor` 的完整 SLG 核心玩法与 2.5D 无极缩放前端，采用 **Go 1.27.5 原生协程 + 无锁 MPSC 无界邮箱组合式 Actor 模型** 落地的分布式 SLG 游戏全栈闭环。

---

## 1. 项目总览与技术选型

| 维度 | 选型与约定 |
| --- | --- |
| 服务端语言与运行时 | **Go 1.27.5**（静态编译 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`，内嵌 `_ "time/tzdata"`） |
| 服务端模块组织 | `server/go.mod` 单模块多包聚合，编译为单一可执行文件 `gameserver`，按 `--kind / --id / --server-id / --server-mode` 启动 5 类节点（`portal / game / alliance / center / insight`） |
| 并发与 Actor 模型 | **组合式 Go Actor 框架**：`Actor[ID, State]` + `ActorGroup` + `ActorManager`，单 goroutine 串行消费 **无锁 MPSC 无界队列 + 1 缓冲 `chan struct{}` 唤醒信号**，业务层**严禁使用分布式锁** |
| 依赖注入与生命周期 | 轻量级结构体字段自动注入容器 `common/di`（小写私有字段 `` `inject:""` `` + 接口自动匹配 + 零 `init()` 注册）+ 各子模块 `*_start.go` 集中注册 + `Lifecycle` 顺序启动/逆序优雅停服 |
| 跨进程通信 | 显式 Protobuf + gRPC（`google.golang.org/grpc` + `google.golang.org/protobuf`），经 `rpc` 门面提供同步 `CallGame / CallAlliance / CallCenter` 与 64 分片保序异步 `PostGame / PostAlliance / PostCenter` |
| 客户端长连接网关 | `github.com/gorilla/websocket`（`/ws`），`varint32` 长度分帧 + 首帧 `RSA/ECB/PKCS1Padding` 密钥交换 + `AES-128/ECB/PKCS5Padding` 全帧加密 + `ClientMsg` Protobuf |
| 入口服 Portal | Go 标准库 `net/http`（`/health`、`/api/sectors?account=xxx` 直连路由与 `/api/gm/*` 调试接口，JSON + CORS） |
| 服务注册与发现 | **etcd v3.5.17** + `go.etcd.io/etcd/client/v3`（基于 Lease/KeepAlive 临时注册与 Prefix Watch 订阅，`game` 节点按 `ServerID` 路由） |
| 数据库（零 Redis） | **MongoDB 5.0.14** + `go.mongodb.org/mongo-driver/v2/mongo`，严格四层逻辑分库：`simplegoactor_global`、`simplegoactor_alliance`、`simplegoactor_s<serverId>`、`simplegoactor_insight`（按节点权限强制隔离集合句柄） |
| 策划数值与配置中心 | 本地极简引导 `server/config/bootstrap.yaml` + 基于 etcd 的 Nacos 风格配置中心（三元组 `{keyPrefix}/config/{namespace}/{group}/{dataId}`，独立 `mongo/net/insight/log/debug/deploy.yml`，三层回退与 `*_default.yml` 自动上报，`log/debug/deploy` 支持 Watch 无锁热更新与 `slog.LevelVar` 秒级切日志）；游戏内 11 张 SLG 数值表由 **Luban 4.11.0** 统一导出 Go 代码（`server/common/xls`）、JSON 与前端 TS（`client/src/config/gen`）；全局分布式逻辑时钟 `common/clock` 支持 GM 集群级快进 |
| 前端客户端 | **Vue 3 + Vite + TypeScript + Pinia + protobufjs + node-forge**，2.5D 等距 7 层 Canvas 无极缩放渲染器（`slgWorldRenderer.ts`）+ 38 张美术精灵，独立运行于 `http://127.0.0.1:5190` |
| 编译、测试与部署 | **纯 Docker 编译与运行**（宿主机无需安装 Go）：华为云 SWR 镜像 + `GOTOOLCHAIN=auto` 自动启用 **Go 1.27.5** 容器执行 `go vet` / `go test` / 交叉编译，产物挂载至 `alpine:3.20` 容器，`deploy/start.bat` / `stop.bat` 一键管理 **15 容器集群**（含 `insight` 运维后台与内置 Etcd 可视化管理） |

---

## 2. 五类节点拓扑、15 容器端口规划与四层分库

默认宿主机端口采用 `+10000` 偏移（`RPC_CONFIG_PORT_OFFSET=10000`），容器名以 `simplegoactor-*` 命名，与同机其他项目零端口冲突：

| 容器服务 | 启动参数 | 宿主机对外端口 | 宿主机 RPC 端口 | 独占/授权 MongoDB 分库 | 核心职责与承载 Actor |
| --- | --- | :---: | :---: | --- | --- |
| `portal` | `--kind=portal --id=1` | HTTP `30000` | `31000` | `global`（`db_sector/db_account`） | 选服直连路由 `/api/sectors`（1~5服）、本地调试 `/api/gm/*` |
| `insight` | `--kind=insight --id=1` | HTTP `30500` | `31500` | `insight`（独占）+ `global`（元数据） | 运维后台 `/api/admin/*`（JWT+Session 双重鉴权与审计）、Nacos 风格「配置中心」（多命名空间/Schema 强校验/CAS 发布/历史 Diff 回滚/gRPC 监听查询/ZIP 导入导出与克隆）、「Etcd 键值浏览」、全集群节点/Actor 监控、时钟/KvK/联盟路由/玩家/区服管理，并直挂 `insight_admin` 静态 SPA 产物 |
| `game1` ~ `game5` | `--kind=game --id=1..5 --server-id=1..5 --server-mode=normal` | WS `30100`~`30104` | `31200`~`31204` | `s1`~`s5` + `global(sector/account)` | 1~5 常规服内城+大地图合一（100% 同构）：`Session/Account/Player/SlgMap/SlgRally/SlgBattle/ServerRank/ServerChat` |
| `game1001` | `--kind=game --id=6 --server-id=1001 --server-mode=kvk` | WS `30105` | `31205` | `s1001` + `global(sector/account)` | KvK 跨服战场（与常规服完全同构，进程内零 RPC 运行内城+战场大地图） |
| `alliance1` ~ `alliance4` | `--kind=alliance --id=1..4` | — | `31400`~`31403` | `simplegoactor_alliance` | 4 节点独立联盟服集群：对齐 LF `AllianceRemoteService` 固定 $2^n$ 槽位路由（`node.alliance_shard_count=4`，`(sectorId-1) & (shardCount-1)`，不随宕机缩容漂移），支持经 etcd `routing/alliance_replace`（`/api/gm/alliance/replace`）将故障槽位定向切至热备节点（编号 `>= 99`）；拆分为 `alliancemgr`（`AllianceMgrActor`）与 `alliance`（`AllianceActor`）两个独立 Actor 包，支持向玩家当前所在服（含 1001）主动回推帮助与科技升级 |
| `center` | `--kind=center --id=1` | — | `31300` | `global`（`kvk/mail/clock/...`） | `SlgKvkSupervisorActor`（5阶段赛程+节流每批50人返乡）、`MailActor`、`ChatActor`、`RankActor`（KvK 跳表三榜）与逻辑时钟持久化广播 |
| `etcd` | v3.5.17 | `42379` | — | — | 服务发现与健康租约 |
| `mongodb` | 5.0.14 | `47017` | — | 三层逻辑分库 | 持久化存储（零 Redis） |

---

## 3. Actor 并发模型与防死锁红线

1. **串行无锁保证**：每个 Actor 由单一 goroutine 串行消费无锁 MPSC 邮箱，状态独占、零互斥锁、零分布式锁。业务层 Service/Manager 严禁使用 `sync.Mutex` / `sync.RWMutex` 维护共享内存状态（所有运行期可变状态一律归属独立 Actor 状态，例如联盟集结索引归属 `SlgRallyMgrActor`、跨服一次性票据归属 `SlgTransferActor`、在线推送直投 `PlayerActor`、大地图异步落盘缓冲句柄归属 `SlgMapActorState`）。
2. **大地图 3 类 Actor 严格单向 DAG 与 LF 风格纯内存异步落盘**：
   - **单一 `SlgMapActor` + 30×30 纯内存九宫格 AOI**：每张 600×600 大地图由单一 `SlgMapActor` 独占全部静态实体、在外部队、主城索引与 30×30（20×20 格/桶）纯内存 AOI 桶，彻底消除跨块 Handover 与边界割裂 Bug；生态补刷采用 36 区时间片轮巡，城防归零原子打飞远离原地 `>= 80` 格。
   - **LF 风格异步写回落盘（`common/mongo.AsyncPersistBuffer` + `SlgMapPersistManager`）**：大地图热路径零同步 DB 阻塞，通过主键写合并、`I+D` 短命实体零 IO 抵消、`25s + rand(0..5s)` 随机错峰抖动、100 条分页 `BulkWrite`（先删后写防唯一索引冲突）、失败自动回填与优雅停服全量排空持久化。
   - 允许同步 `CallProto`：`PlayerActor -> SlgMapActor`、`PlayerActor -> SlgRallyActor`。
   - 严禁反向 `CallProto`，必须使用非阻塞 `PostProto`：`SlgMapActor <-> SlgBattleActor`（开战/增援/战毕回写）、`SlgRallyActor -> SlgMapActor`（集结发车）、`SlgMapActor / SlgBattleActor -> PlayerActor / SessionActor`（归城入账、强飞坐标同步、AOI 与战斗帧推送）。
3. **跨服同构切服状态机（`MIGRATE_SERVER / CROSS_FIGHT_ENTER / CROSS_FIGHT_EXIT`）**：
   - 原服 `PlayerActor` 串行冻结 -> 二次校验无在外部队 -> 摘城或设置 `CROSS_WAR_SHADOW` 虚影 -> 序列化完整 `DbPlayer` 快照通过 `GameRpc.TransferPlayerIn` 交接目标同构 `Game` -> 目标服落库建城并签发 30 秒一次性 `transferToken` -> 原服下发 `SlgServerRedirectPush` -> 客户端自动无缝重连目标 WS 完成登录。
4. **编码、拆分、命名与注释规范**：
   - 源码、YAML、Markdown 使用 UTF-8（无 BOM）+ LF；Windows `.bat` 脚本使用 UTF-8（无 BOM）+ CRLF 且仅使用 `%~dp0` 相对路径。
   - 禁止在业务包中使用 `init()` 做隐式注册；所有 DI Bean 统一在 `*_start.go` 中显式注册，且所有奇数客户端请求 `MsgId` 必须在 `game_start.go` 的 `network.BindHandlers` 中全量绑定（由 `TestAllNodeKindsDIWiring` 强制验收）。
   - **包与职责拆分**：尽量 1 个 `type ... struct` 独立 1 个 `.go` 文件；Controller/Handler 只负责薄入口，Service + Manager 经 DI 负责领域逻辑；1 个 Actor 独立 1 个包与 1 个 `*ActorHandler`（以 `/***************玩家请求***************/` 与 `/***************非玩家请求***************/` 分组并标明 `//功能：（来源 -> 目标Actor）说明。`，统一直接传入服务回调不写匿名闭包）；每个业务模块的 `actor/` 目录严格仅保留 3 个核心文件（`*_actor.go`、`*_actor_id.go`、`*_actor_state.go`），其余数据模型一律放至模块 `model/` 包；`common/db/subdoc/<module>` 按领域分包；每个客户端协议 Handler 独立 1 个 `msg_*_handler.go` 文件；Protobuf 视图转换拆分至 `*_proto_manager.go`；纯无状态数值公式与计算辅助独立至 `util/` 包。
   - **协议职责单一与显式调用**：严禁在 Actor 内部协议中使用 `OpType`/`CmdType` 聚合多操作大 `switch`，每个操作必须对应独立一对 `<Action>Ask` / `<Action>Answer`；跨进程 RPC 在调用点显式使用 `rpc.CallGame` / `rpc.CallAlliance` / `rpc.CallCenter` / `rpc.Post*`，进程内 Actor 通信显式使用 `actor.CallProto` / `actor.PostProto` / `actor.BroadcastProto` / `actor.FinalizeProto` / `actor.Serve`（与 Kotlin 版对齐，`*With` 变体仅用于单元测试多实例隔离）；**凡内部封装了 Actor 调用的 Service/Manager 辅助方法必须见名知意地以 `Call<XxxActor><Action>` / `Post<XxxActor><Action>` / `Broadcast<XxxActor><Action>`（私有方法用 `call...`/`post...`）命名**，使调用点一眼识别同步/异步及目标 Actor；禁止在方法体内嵌套定义局部匿名函数（`:= func(...)`）或内联匿名结构体（`var ... struct { ... }`）。
   - **严禁魔法数字与严格全名小驼峰**：业务枚举与状态分支一律使用 Protobuf 枚举、`common/xls` 枚举或 `common/define` / 模块 `util` 命名常量，严禁散落魔法数字；方法接收者、`` `inject:""` `` 注入字段及核心领域局部变量必须使用完整小驼峰（如 `gameRpcImpl *GameRpcImpl`、`slgCityService *slgcity.SlgCityService`、`player := playerActor.State.Player`），禁止使用 `impl` / `svc` / `mgr` / `pm` 等缩写；Service/Manager 处理请求入口统一采用见名知意的 `Handle<Verb><DomainObject>` 命名。
   - **三级注释与步骤注释风格**：类/结构体/接口使用 `/*\n描述\n*/`；方法与函数使用 `/*\n功能: MethodName 描述\n*/`；结构体成员、依赖注入字段与 `const` 常量均使用行尾 `//描述`（注入字段需说明使用了目标 Bean 的哪项能力）；`main` 入口及 Service/Manager/Rpc 内多步骤业务流程均按 `// 1. ...`、`// 2. ...` 分步注释。
