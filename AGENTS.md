# SimpleGoActor 五子棋分布式游戏项目架构与开发规范（AGENTS.md）

本文档记录 `SimpleGoActor` 项目经需求对齐后达成共识的完整架构、Actor 并发模型、通信协议、业务规则、目录规范、编码约定与纯 Docker 编译部署方案。**所有后续编码与重构必须严格遵循本规范。**

> **项目定位**：参考 `SimpleKtActor` 的目录结构与组合式 Actor 架构，使用 **Go 原生协程（goroutine）+ Channel** 重构分布式游戏服务端，聚焦落地 **经典五子棋** 单一完整闭环（含登录选服、跨服互踢、豆子经济与无锁扣退、每日领豆、全局匹配、15×15 对弈、纯内存断线重连与战绩积分结算），剥离其他玩法及社交/商业化外围系统，专注体验 Go 语言编写分布式 Actor 服务的工程实践。

---

## 1. 项目总览与技术选型

| 维度 | 选型与约定 |
| --- | --- |
| 服务端语言与运行时 | **Go 1.24**（静态编译 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`，内嵌 `_ "time/tzdata"` 支持上海时区） |
| 服务端模块组织 | `server/go.mod` 单模块多包聚合，编译为单一可执行文件 `gameserver`，按 `--kind` / `--id` 启动四类节点 |
| 并发与 Actor 模型 | **组合式 Go Actor 框架**：`Actor[ID, State]` + `ActorGroup` + `ActorManager`，单 goroutine 串行消费 **无锁 MPSC 无界队列 + 1 缓冲 `chan struct{}` 唤醒信号**，业务层**严禁使用分布式锁** |
| 依赖注入与生命周期 | 轻量级结构体字段自动注入容器 `common/di`（小写私有字段 `` `inject:""` `` + 接口自动匹配 + 零长参构造）+ 各子模块 `*_start.go` 集中注册 + 统一 `Lifecycle` 分层顺序初始化与逆序优雅停服 |
| 跨进程通信 | 显式 Protobuf + gRPC（`google.golang.org/grpc` + `google.golang.org/protobuf`），经 `Cluster` 门面提供 `Call(ctx, ...)` 与异步 `Post(...)` |
| 客户端长连接网关 | `github.com/gorilla/websocket`（`/ws`），完整复现 `SimpleKtActor` 帧协议：varint32 长度分帧 + RSA 密钥交换 / 128-bit AES 全帧加密 + `ClientMsg` Protobuf |
| 入口服 Portal | Go 标准库 `net/http`（`GET /game` 返回 JSON，支持 CORS，不使用 Protobuf） |
| 服务注册与发现 | **etcd v3.5.17** + Go 官方 `go.etcd.io/etcd/client/v3`（节点级 `NodeKind + NodeId` 基于 Lease/KeepAlive 临时注册与 Prefix Watch 订阅） |
| 数据库 | **MongoDB 5.0.14** + `go.mongodb.org/mongo-driver/v2/mongo`（账号原子占位与跨服互踢、玩家主档存盘、原子自增 ID；**不引入 Redis**） |
| 游戏数值与节点配置 | 节点/基础设施配置使用 YAML（`gopkg.in/yaml.v3`）+ 环境变量覆盖；游戏内数值与规则配置统一使用 **Luban 4.11.0 Excel**（`excel/Excels/GlobalConfig.xlsx` 导出 Go 代码 `server/common/xls` 与 JSON `server/config/json/`） |
| 日志与命令行 | Go 标准库 `log/slog`（结构化日志，支持文本/JSON）+ 标准库 `flag` |
| 游戏客户端 | 精简版 **Vue 3 + Vite + TypeScript + Pinia** + `protobufjs`（静态导出）+ `node-forge`（RSA/AES），独立本地运行，不打入 Docker |
| 编译、测试与部署 | **纯 Docker 编译与运行**（宿主机无需安装 Go）：华为云 SWR 加速镜像，`golang:1.24-alpine` 容器负责 `go test` 与交叉编译，产物挂载至 `alpine:3.20` 容器，通过 `deploy/start.bat` / `stop.bat` 一键管理 **8 容器集群** |

---

## 2. 业务范围边界

### 2.1 本期实现（五子棋完整闭环）

1. **入口与登录体系**：Portal 轮询分配健康 Game 节点 -> RSA/AES 加密 WebSocket 握手 -> 调试账号登录 -> MongoDB 原子占位与同服/跨服账号互踢 -> 固定 1 服区服列表 -> 角色登录与初始化 -> 心跳保活。
2. **玩家档案与豆子经济**：
   - 新玩家建档默认初始 `1000` 欢乐豆、`1000` 积分。
   - **每日领豆**：按上海时区自然日每人每日可免费领取一次豆子（默认 `200` 豆，可配置），由 `PlayerActor` 串行校验 `lastClaimDay` 防止并发重复领取。
   - **无锁资金守恒**：匹配前在 `PlayerActor` 邮箱内串行校验余额与在局/排队互斥，预扣 `50` 豆；远端入队失败立即原地回滚；匹配成功前主动取消或断线取消，**仅在 `Center.GomokuMatchActor` 确认移出成功后**才退还 `50` 豆。
3. **经典五子棋对弈**：
   - 全局 FIFO 匹配队列，凑满 2 人随机分配执黑/执白（黑棋先手），轮询分配健康 `Room` 节点创建纯内存对局。
   - `15 × 15` 无禁手棋盘，支持落子（`GomokuMoveReq`）、主动认输（`GomokuResignReq`）、发起求和（`GomokuDrawOfferReq`）、回应求和（`GomokuDrawRespondReq`），横/竖/斜连成 `>= 5` 子判胜，225 格满盘判和，无单步超时判负。
4. **纯内存断线重连**：
   - 对局状态纯内存保存在 `Room.GomokuRoomActor`，不入 MongoDB。
   - 任意一方（甚至双方）断线绝不判负、绝不毁房，向对手推送离线状态；重连登录 1 服（即使路由到另一台 `Game` 节点）自动查 `Center.GomokuRoomMgrActor` 恢复路由并下发全量 `GomokuRoomSnapshotPush` 续弈。
5. **终局结算与离线落库**：
   - 开局后不退入场豆，终局胜/负/和均不发豆；积分胜 `+10`、负 `-10`（最低 `0`）、和棋不变，并累加胜/负/平战绩。
   - 在线玩家通过 `Cluster.PostGame` 回调其 `PlayerActor` 串行结算并推送 `GomokuGameOverPush` + `PlayerInfoPush`；离线玩家直接原子落库更新 `db_player`。

### 2.2 明确不做（保持项目聚焦）

- 不做：72 小时棋谱回放、世界/房间/私聊聊天、积分/豆子排行榜、Redis、Insight 运维服与分布式逻辑时钟、Luban Excel 配置表、商城、任务、活动、公会、好友、拍卖行、邮件、统一道具背包、SLG 及其他棋牌/休闲玩法。

---

## 3. 仓库目录结构与 Go 包规划

顶层目录严格对齐 `SimpleKtActor` 的结构风格：

```text
SimpleGoActor/
├── AGENTS.md                         # 本架构共识与编码规范文档
├── README.md                         # 项目说明与快速启动文档
├── excel/                            # Luban 4.11.0 策划配置表与一键导出脚本（对齐 Kotlin / Java 版）
│   ├── Excels/                       # GlobalConfig.xlsx / __tables__.xlsx / __beans__.xlsx / __enums__.xlsx
│   ├── Defines/                      # Luban 内置 schema 定义
│   ├── Tools/Luban/                  # 自包含 Luban 4.11.0 工具链（含 go-json / typescript-json）
│   ├── luban.conf                    # Luban 导出目标定义（server -> xls / client -> cfg）
│   └── 导出配置.bat                   # 一键导出 Go 代码（server/common/xls）、JSON 与前端 TS
├── protobuf/                         # 全链路 Protobuf 定义与一键导出脚本
│   ├── client/                       # 客户端 <-> 服务端业务协议
│   │   ├── msgId.proto               # 仅定义 enum MsgId（Req 奇数、Resp/Push 偶数）
│   │   ├── common.proto              # 公共结构（ClientMsg、LoginType、PlayerBrief、SectorInfo）
│   │   ├── error.proto               # 统一业务错误码（无通用 MsgErrorPush）
│   │   ├── login.proto               # 心跳、账号登录、1服列表、角色登录、每日领豆、互踢与档案推送
│   │   └── gomoku.proto              # 五子棋匹配、取消、落子、认输、求和、快照、状态与结算推送
│   ├── rpc/                          # 服务端跨进程 gRPC 与 Actor 内部协议（Ask / Answer）
│   │   ├── game_rpc.proto            # Game 对外 gRPC（互踢、下行推送、匹配成功通知、终局结算回调）
│   │   ├── center_rpc.proto          # Center 对外 gRPC（匹配、取消、重连路由查询、路由销毁）
│   │   ├── gomoku_room_rpc.proto     # Room 对外 gRPC（建房、重连、离线、落子、认输、求和）
│   │   └── actor_internal.proto      # 进程内 Actor 邮箱内部消息（Session/Account/Player/Match/RoomMgr/Room）
│   └── 导出协议.bat                   # 一键导出 Go 服务端 .pb.go（Docker 内执行）与前端 static JS/TS
├── server/                           # Go 单模块多包服务端主工程
│   ├── go.mod                        # 模块名：simplegoactor/server
│   ├── go.sum
│   ├── config/
│   │   ├── default.yaml              # 节点与基础设施部署配置（node / log / etcd / mongo，支持环境变量覆盖）
│   │   ├── embed.go                  # //go:embed json/*.json（内嵌 Luban JSON 作为默认兜底数据源）
│   │   └── json/                     # Luban 导出的服务端配置 JSON（tbglobalconfig.json）
│   ├── server/
│   │   └── main.go                   # 统一启动入口：解析 --kind / --id / --config，拉起对应节点
│   ├── common/                       # 公共基础设施与生成协议代码
│   │   ├── common_start.go           # 唯一模块启动入口（CommonStart）
│   │   ├── actor/                    # 组合式 Go Actor 框架（MPSC 无锁无界邮箱 + ActorGroup + ActorManager）
│   │   │   ├── mailbox.go            # 基于 atomic.Pointer 的无锁 MPSC 无界队列 + chan struct{} 信号
│   │   │   ├── actor.go              # Actor[ID, State] 运行时容器与单 goroutine 主循环
│   │   │   ├── actor_group.go        # ActorGroup[ID, State] 实例注册表与关闭竞态等待
│   │   │   ├── actor_registry.go     # ProtoSpawn / ProtoRequest / ProtoRequestSpawn 注册器与校验
│   │   │   ├── actor_manager.go      # 全局 ActorManager（CallProto / PostProto / BroadcastProto / FinalizeProto）
│   │   │   └── actor_test.go         # Actor 串行性、无锁并发、关闭竞态、OnClose 与优雅排空单测
│   │   ├── config/                   # 部署 YAML 加载与 Luban ConfigService（含 Global() 只读快照与热重载校验）
│   │   ├── xls/                      # Luban 导出的 Go 强类型策划表代码（Tables / TbGlobalConfig / GlobalConfig）
│   │   ├── crypto/                   # RSA 密钥交换与 AES-128/ECB/PKCS5Padding 加解密编解码
│   │   ├── db/                       # 纯 MongoDB 持久化文档定义（对齐 Kotlin/Java common/db，无 Repository）
│   │   │   ├── db_account.go         # DbAccount 账号占位文档（db_account）
│   │   │   ├── db_player.go          # DbPlayer 玩家主档文档（db_player）
│   │   │   └── db_id_seq.go          # DbIdSeq 原子自增序列文档（db_id_seq）
│   │   ├── mongo/                    # MongoDB 基础设施（对齐 Kotlin/Java common/mongo）
│   │   │   ├── mongo.go              # MongoService 客户端连接与生命周期
│   │   │   ├── db_collection.go      # 泛型 DbCollection[ID, Data] 集合封装（内置超时 context）
│   │   │   └── db.go                 # 全局 Db 集合注册表（Db.DbAccount / Db.DbPlayer / Db.DbIdSeq）
│   │   ├── id/                       # 原子自增 ID 服务（对齐 Kotlin/Java IdService）
│   │   │   └── id_service.go         # db_id_seq 原子自增 ID 分配（playerId / roomId）
│   │   ├── lifecycle/                # 统一服务接口 IService 与顺序启动/逆序关闭管理
│   │   ├── logging/                  # slog 结构化日志初始化与调用来源上下文
│   │   ├── di/                       # 轻量级结构体字段自动注入容器（支持小写私有字段 `inject:""`、接口匹配与分层启停）
│   │   ├── etcd/                     # etcd v3 Lease 注册、Prefix Watch 订阅、NodeKind/NodeId/NodeInfo 与轮询发现
│   │   ├── netcodec/                 # varint32 长度分帧编解码工具
│   │   ├── proto/                    # protoc 生成的 Go 代码（clientpb / rpcpb）
│   │   │   ├── clientpb/
│   │   │   └── rpcpb/
│   │   └── rpc/                      # gRPC Server、健康检查、连接池（NodeSubscriber）与 Cluster(Call/Post) 门面
│   ├── portal/                       # Portal 入口服
│   │   ├── portal_start.go           # 唯一模块启动入口（PortalStart）
│   │   └── modules/
│   │       └── gateway/              # Portal HTTP 服务（service.go / controller/game_controller.go）
│   ├── game/                         # Game 逻辑服
│   │   ├── game_start.go             # 唯一模块启动入口（GameStart）
│   │   └── modules/
│   │       ├── actorhandler/         # 本节点全部 Actor 消息注册（session / account / player）
│   │       ├── network/              # WebSocket 服务（/ws）、连接管道、ClientMsg 分发器与 Handler 注册表
│   │       ├── rpc/                  # GameRpcImpl（对外 gRPC 服务实现）
│   │       ├── session/              # 会话领域：service.go / actor(3文件) / manager/ / handler/
│   │       ├── account/              # 账号领域：service.go / actor(3文件) / manager/ / handler/
│   │       ├── player/               # 玩家领域（含每日领豆与5分钟定时存盘）：service.go / actor(3文件) / manager/ / model/ / handler/
│   │       └── gomoku/               # 五子棋接入领域：service.go / manager/ / handler/
│   ├── center/                       # Center 中心服
│   │   ├── center_start.go           # 唯一模块启动入口（CenterStart）
│   │   └── modules/
│   │       ├── actorhandler/         # 本节点全部 Actor 消息注册（gomoku_match / gomoku_room_mgr）
│   │       ├── rpc/                  # CenterRpcImpl（对外 gRPC 服务实现）
│   │       ├── gomokumatch/          # 匹配队列领域：service.go / actor(3文件) / manager/ / model/
│   │       └── gomokuroommgr/        # 房间路由领域：service.go / actor(3文件) / manager/ / model/
│   └── room/                         # Room 对局服
│       ├── room_start.go             # 唯一模块启动入口（RoomStart）
│       └── modules/
│           ├── actorhandler/         # 本节点全部 Actor 消息注册（gomoku_room）
│           ├── rpc/                  # GomokuRoomRpcImpl（对外 gRPC 服务实现）
│           └── gomoku/               # 五子棋对局领域：service.go / actor(3文件) / manager/ / model(GomokuBoard)
├── client/                           # 精简版 Vue 3 + Vite + TypeScript + Pinia 游戏客户端
│   └── src/
│       ├── components/               # LoginView / LobbyView / gomoku(GomokuBoard, GomokuRoomView)
│       ├── net/                      # portalApi / cryptClientCodec / gameSocket / errorText
│       ├── stores/                   # gameStore（登录、档案、匹配、对局状态）
│       └── proto/                    # 由 protobuf/导出协议.bat 生成的静态 JS/TS 协议代码
└── deploy/                           # Docker Compose 8 容器一键编译、测试与部署目录
    ├── docker-compose.yml            # etcd / mongodb / portal / game1-2 / center / room1-2
    ├── .env.example                  # 镜像与宿主机端口映射模板（华为云 SWR 源）
    ├── start.bat                     # Docker 编译/单测 -> 同步二进制与配置 -> 按依赖拉起 8 容器
    ├── stop.bat                      # 按依赖逆序优雅停服（确保 Game 刷盘完成后再停中间件）
    └── data/                         # 挂载目录（gameserver/ 二进制与配置、mongodb/etcd 数据、go-cache/）
```

---

## 4. 四类节点拓扑、端口自增与通信架构

### 4.1 节点角色与端口自增规则

同类型节点按 `--id=<N>`（正整数，默认 `1`）自动递增端口：
- 内部 gRPC 监听端口：`baseRpcPort + id - 1`
- 对外监听端口：`basePublicPort + id - 1`
- etcd 注册对外暴露端口：`basePublicPort + portOffset + id - 1`

| NodeKind | 默认实例数 | 容器对外基准端口 | 宿主机默认映射端口（`portOffset=10000`） | 容器 RPC 基准端口 | 宿主机 RPC 映射端口 | 核心职责 | 承载 Actor |
| --- | :---: | :---: | :---: | :---: | :---: | --- | --- |
| `portal` | 1 | HTTP `20000` | `30000` | `21000` | `31000` | Game/Center/Room 就绪后，轮询返回健康 Game 的 IP 与对外 WS 端口（`30100` / `30101`） | 无业务 Actor |
| `game` | 2 | WS `20100+` | `30100` / `30101` | `21200+` | `31200` / `31201` | WS 加密接入、账号原子占位与互踢、1 服选服、玩家主档/豆子/积分/每日领豆、五子棋客户端请求接入 | `SessionActor`、`AccountActor`、`PlayerActor` |
| `center` | 1 | — | — | `21300` | `31300` | 五子棋全局 FIFO 匹配队列、纯内存房间路由表（重连查询与防重校验） | `GomokuMatchActor`、`GomokuRoomMgrActor` |
| `room` | 2 | — | — | `21400+` | `31400` / `31401` | 五子棋纯内存对局引擎与胜负和仲裁 | `GomokuRoomActor` |

> **多项目同机并跑防冲突约定**：鉴于同机还有 `SimpleKtActor` 与 `SimpleJavaActor`（默认占用 `20xxx`/`21xxx`/`36379`/`37017`/`38xxx`/`5180` 端口），`SimpleGoActor` 默认采用 **`+10000` 宿主机端口偏移**（`RPC_CONFIG_PORT_OFFSET=10000`），容器内端口逻辑保持不变，宿主机端口全部落入 `30xxx`/`31xxx`/`42379`/`47017`（前端 Vite 用 `5190`），并在 `docker-compose.yml` 显式声明 `name: simplegoactor`，确保与另外两个项目同机并发启停时零端口、零容器名冲突。

### 4.2 跨进程通信链路与 `Cluster` 门面

```text
上行：Client --WS(RSA/AES+Protobuf)--> Game(Session/Account/PlayerActor) --gRPC--> Center / Room
下行：Center / Room --gRPC--> Game(PlayerActor / SessionActor) --WS--> Client
```

- **服务发现与连接池（`NodeSubscriber`）**：
  - 每个节点启动时向 etcd 写入临时租约键 `/simplegoactor/nodes/<kind>/<nodeId>`，值为 JSON 编码的 `NodeInfo`（`kind`、`nodeId`、`privateIp`、`privateRpcPort`、`publicIp`、`publicWsPort`、`publicHttpPort`、`portOffset`、`startInstant`、`processName`），并通过 `KeepAlive` 自动续约、停服时 `Revoke` 立即摘除。
  - `NodeSubscriber` 通过 etcd Prefix Watch 订阅目标 `NodeKind` 的实例列表变更：若 `privateIp`、`privateRpcPort` 与 `startInstant` 未变则复用已有 `*grpc.ClientConn`；节点重启（`startInstant` 变化）或地址变更时自动重建连接；节点下线时关闭旧连接。
- **`Cluster` 强类型门面**：
  - `Call*`：接收 `ctx context.Context`（若未设置截止时间则默认附加 10 秒 timeout），同步阻塞等待远端 gRPC 返回 `(resp, err)`，适用于需要远端裁决结果的场景（匹配、取消、互踢、重连查询、落子/认输/求和）。
  - `Post*`：在受控异步 goroutine（带 `recover` 和独立 timeout context）中执行 fire-and-forget 投递，**绝不阻塞当前 Actor 主循环**，适用于下行推送、匹配成功通知、断线离线通知、终局结算回调与路由销毁。

---

## 5. Go 组合式 Actor 并发框架设计（核心规范）

本框架在架构概念上严格对齐 `SimpleKtActor` 的组合式 Actor 模型，在底层机制上充分使用 Go 原生并发原语（`goroutine` + `chan` + `select` + `sync/atomic.Pointer` + `context.Context` + Go 泛型）。

### 5.1 核心组件

| 组件 | 职责 |
| --- | --- |
| `ActorID` 约束 | `comparable` + `String() string`，支持作为 Go map key（如 `PlayerActorID{PlayerID int64}`、单例 `GomokuMatchActorID{}`） |
| `UnboundedMailbox[T]` | **无锁无界邮箱**：采用经典 Vyukov MPSC 无锁链表（`sync/atomic.Pointer[mailboxNode[T]]`）实现 wait-free/lock-free 多生产者入队，搭配 1 缓冲 `notifyCh chan struct{}` 唤醒单消费者；支持 `Push`（永不阻塞、永不丢消息）、`Pop`、`Close` 与 `Drain` |
| `Actor[ID, State]` | 运行时容器：持有 `ID`、`State`、`UnboundedMailbox`、`closeCh chan struct{}`、`doneCh chan struct{}`、`closed atomic.Bool` 与 `closeHooks []func()`；启动唯一 `go a.mainLoop()` 串行处理消息 |
| `ActorGroup[ID, State]` | 同类 `ActorID` 实例注册表：管理存活 Actor 映射、`acceptingSpawn atomic.Bool` 与优雅停服；处理**关闭窗口竞态**（当旧实例已标记 `closed` 但尚未执行完 `OnClose` 移除时，新到的可 `Spawn` 消息会等待旧实例 `<-existing.Done()` 后再原子创建新实例，防止同 ID 新旧重叠） |
| `ActorRegistry[ID, State]` | 类型化消息注册表，支持三种原语：`ProtoSpawn`、`ProtoRequest`、`ProtoRequestSpawn`；启动期校验入参必须以 `Ask` 结尾、出参必须以 `Answer` 结尾，且 `XxxAsk` 必须与 `XxxAnswer` 严格一一对应 |
| `ActorManager` | 节点级 Actor 管理入口，提供 `CallProto`、`PostProto`、`BroadcastProto`、`FinalizeProto` |

### 5.2 三种消息注册原语

| 原语 | `spawn` | `request` | 语义与典型场景 |
| --- | :---: | :---: | --- |
| `ProtoSpawn[ID, State, Ask, Answer]` | `true` | `false` | 仅在 Actor 不存在时创建并初始化（已存在则返回 `ErrActorAlreadyExists` / `nil`）。例：`SessionConnectedAsk`、`GomokuRoomCreateAsk` |
| `ProtoRequest[ID, State, Ask, Answer]` | `false` | `true` | 仅发给已存在的 Actor（不存在或已关闭则返回 `ErrActorNotFound`）。绝大多数业务操作使用此原语 |
| `ProtoRequestSpawn[ID, State, Ask, Answer]` | `true` | `true` | 不存在时自动创建（回调收到 `spawning = true`），已存在时直接处理（`spawning = false`）。例：常驻单例 `GomokuMatchActor`、`GomokuRoomMgrActor` |

### 5.3 执行语义、超时、销毁与死锁红线

1. **串行无锁保证**：每个 Actor 只有唯一一个 `mainLoop` goroutine 消费邮箱，单条消息从开始到返回（即使内部执行了 MongoDB I/O 或 `Cluster.Call`）期间不会取出下一条消息，因此对 `actor.State` 的一切读写均天然并发安全、无需加锁。
2. **`CallProto` 与 `PostProto`**：
   - `CallProto(actorManager, id, ask)`：为请求分配 1 缓冲 `replyCh`，投递至邮箱后内置默认超时等待返回（无需在业务层透传 `context.Context`）；Handler 内的 `panic` 会被 `recover` 捕获记录日志并作为 `error` 传回调用方。
   - `PostProto(id, ask, initialState...)`：非阻塞投递，不等待结果（`initialState` 仅允许搭配 `ProtoSpawn` 传入不可序列化的进程内对象，如 `*websocket.Conn`）；Handler 内的 `panic` 会被 `recover` 捕获记录错误日志，**不导致该 Actor 主循环崩溃退出**。
3. **优雅关闭与排空**：
   - 在邮箱内调用 `actor.Close()` 标记关闭并触发 `closeCh`；当前消息处理完毕后退出 `mainLoop`。
   - `defer` 清理流程严格按序执行：① 排空邮箱残留消息并向等待中的 `CallProto` 返回 `ErrActorNotFound` -> ② 依次执行所有 `OnClose` 钩子 -> ③ 从 `ActorGroup` 移除自身 -> ④ `close(doneCh)` 唤醒所有 `Join` / 重建等待者。
   - 停服阶段调用 `FinalizeProto`：先关闭 `acceptingSpawn` 拒绝新建 -> 广播停服消息（处理器中保存数据并调用 `actor.Close()`）-> 等待组内全部 Actor `<-doneCh` 退出（带优雅超时保护）。
4. **并发红线（严禁触碰）**：
   - **严禁自调用死锁**：Actor A 绝对禁止在自身邮箱内 `CallProto` 自己（内部逻辑直接调函数，异步自发请用 `PostProto`）。
   - **严禁双向互调死锁（A ⇄ B）**：严格维持单向调用层级（`Session -> Account -> Player -> Center -> Room`），反向通知一律使用 `PostProto` / `Cluster.Post`。
   - **定时任务禁止直读写 Actor 状态**：例如每 5 分钟存盘定时器只负责触发 `BroadcastProto(PlayerSaveTickAsk)`，由各 `PlayerActor` 在自身邮箱内串行检查脏标记并落库。

---

## 6. Protobuf 与网络编解码规范

### 6.1 Protobuf 硬性命名与格式约定

| 通信方向 | 后缀 | 示例 |
| --- | --- | --- |
| 客户端 -> Game 请求 | `Req` | `GomokuMatchStartReq`、`DailyClaimReq` |
| Game -> 客户端 响应 | `Resp` | `GomokuMatchStartResp`、`DailyClaimResp` |
| 服务端 -> 客户端 推送 | `Push` | `GomokuRoomSnapshotPush`、`PlayerInfoPush` |
| 服务端内部 RPC / Actor 请求或通知 | `Ask` | `CenterGomokuMatchStartAsk`、`PlayerSaveTickAsk` |
| 服务端内部 RPC / Actor 返回 | `Answer` | `CenterGomokuMatchStartAnswer`、`SessionSendMsgAnswer` |

- `protobuf/client/msgId.proto` **仅定义 `enum MsgId`**，`Req` 必须为**奇数**，`Resp` 与 `Push` 必须为**偶数**；不设通用 `MsgErrorPush`，业务错误统一在各 `XxxResp.code` 返回。
- 每个业务 `.proto` 中：`Req` 与 `Resp` 成对紧邻不留空行，组间留空行；`Push` 独立分组；公共结构与枚举统一写在 `//////////下面是一些结构//////////` 下方；**所有字段与枚举项带行尾中文注释，且同一块内 `//` 按列对齐**。
- 所有业务 ID（`playerId`、`roomId`）在 Go 中用 `int64`，在 Protobuf 中用 `int64`，前端统一以十进制字符串传递与展示防止 JS `Number` 精度丢失。
- 内部 RPC 与 Actor 邮箱直接透传 Protobuf，禁止重复编写冗余的 Go Request/Reply Bean 包装类。

### 6.2 客户端 WebSocket 加密与分帧管道（完整对齐 `SimpleKtActor`）

客户端连接 `ws://{host}:{port}/ws` 后，每条 Binary WebSocket Frame 按以下顺序处理：

```text
[入站] Binary Frame -> varint32 长度分帧解码 -> CryptCodec 解密 -> proto.Unmarshal(ClientMsg) -> SessionActor 路由
[出站] proto.Marshal(ClientMsg) -> CryptCodec 加密 -> varint32 长度前缀编码 -> Binary Frame（单写 goroutine 串行写回）
```

1. **握手阶段（首帧）**：客户端生成 RSA 密钥对并将 X.509 公钥作为首帧发送 -> Game 生成随机 128-bit AES 密钥，用客户端 RSA 公钥（`RSA/ECB/PKCS1Padding`）加密后作为首帧回包 -> 握手完成，Game 通过 `PostProto(SessionActorID, SessionConnectedAsk, initialState)` 创建 `SessionActor`。
2. **业务阶段（后续全部帧）**：全帧使用协商的 128-bit AES 密钥进行 `AES-128/ECB/PKCS5Padding` 加解密（保持与 `SimpleKtActor/client` 的 `cryptClientCodec.ts` 完全兼容）。
3. **超时与串行写**：读超时 `30s`（依赖客户端定时心跳保活）、写超时 `20s`；每个连接配备独立的带缓冲发送 channel 与唯一写 goroutine，防止多协程并发写同一个 `*websocket.Conn`。

---

## 7. 核心业务流程与数据一致性设计

### 7.1 登录、1 服选服与账号互踢

1. 客户端请求 Portal `GET /game`，获取 `{ "ip": "...", "port": 20100 }` 后建立加密 WebSocket。
2. `SessionActor` 处理心跳与 `AccountLoginReq`，调用本节点 `AccountService` -> `AccountActor` 执行占位：
   - **同节点已存在 `AccountActor`**：向旧连接下发 `AccountLogoutPush(LogoutOtherLogin)` 并关闭旧连接，同时向本次新连接返回 `AccountFailPush(LoginAlreadyLogin)`，由客户端提示或重试。
   - **同节点不存在 `AccountActor`**：对 MongoDB `db_account` 执行原子占位（`FindOneAndUpdate` 抢占 `gameNodeId == 0` 或无文档则 `InsertOne`）；若主键冲突则读取旧 `gameNodeId` 经 `Cluster.CallGame` 跨服互踢（若目标 Game 失联且 `loginAt` 物理时间超过 1 分钟，则原子清空过期占位后允许重试），本次返回 `AccountFailPush(LoginAlreadyLogin)`。
3. 占位成功后返回 `AccountLoginResp` -> 客户端请求 `SectorListReq`（固定返回 1 服）-> 请求 `PlayerLoginReq(sectorId = 1)` 创建并初始化 `PlayerActor` -> 同步玩家档案（`PlayerInfoPush`）并查询 `Center.GomokuRoomMgrActor` 是否存在未结束对局 -> 推送 `PlayerLoginFinishPush`（若在局内则触发 `Room.PlayerReconnect` 下发 `GomokuRoomSnapshotPush`）。

### 7.2 豆子经济、每日领豆与五子棋匹配/对弈/重连/结算

- **玩家主档存盘策略**：首次建档立即写入 MongoDB；在线期间所有状态变更由 `PlayerActor` 串行修改并置 `dirty = true`，后台每 5 分钟向所有 `PlayerActor` 广播 `PlayerSaveTickAsk` 仅对脏数据存盘；正常下线或优雅停服时强制保存最终状态后再释放 `db_account` 占位。
- **每日领豆（`DailyClaimReq` / `DailyClaimResp`）**：`PlayerActor` 取当前上海时区日期 `YYYY-MM-DD`，若 `lastClaimDay == today` 返回 `DailyAlreadyClaimed`，否则增加 `dailyClaimBeans`、更新 `lastClaimDay`、标脏并推送最新 `PlayerInfoPush`。
- **匹配与无锁退豆**：
  1. `GomokuMatchStartReq`：`PlayerActor` 串行校验未排队、未在房且 `beans >= matchEntryFee(50)` -> 预扣 `50` 豆并标记 `matching = true` -> `Cluster.CallCenter(GomokuMatchStart)` -> 若远端失败或超时，原地退还 `50` 豆并恢复 `matching = false`。
  2. `GomokuMatchCancelReq`（或排队中掉线自动取消）：`PlayerActor` 调用 `Cluster.CallCenter(GomokuMatchCancel)` -> **仅当 Center 返回 `removed == true`** 才在邮箱内退还 `50` 豆，杜绝“既退豆又开房”竞态。
  3. 凑满 2 人：`Center.GomokuMatchActor` 出队两人、随机黑白、通过 `IdService` 分配 `roomId`、轮询选择健康 `Room` 调用 `CreateGomokuRoom` -> 成功后向 `Center.GomokuRoomMgrActor` 登记双向路由 `(playerId -> roomId, roomNodeId)` -> 异步 `PostGame` 通知双方 `GameGomokuMatchSuccessAsk`。
- **对弈与纯内存重连**：
  - `Room.GomokuRoomActor` 持有纯内存 `GomokuBoard`（15×15 棋盘、当前执子方、落子步数、最后一手、待回应求和方、双方在线状态与 `gameNodeId`）。
  - 玩家断线 -> Game 通知 `Room.PlayerOffline` -> 房间标记该玩家离线并向对手推 `GomokuPlayerStatusPush(online=false)`，不判负不毁房。
  - 玩家重连 -> Game 查询 Center 路由 -> 调 `Room.PlayerReconnect(newGameNodeId, latestBrief)` -> 房间更新路由并向双方/本人推在线状态与全量 `GomokuRoomSnapshotPush`。
- **终局结算**：
  - 落子五连、满盘 225 子、主动认输、同意求和任一触发终局 -> 计算双方 `scoreDelta`（胜 `+10` / 负 `-10` 最低 `0` / 和 `0`）-> 异步回调双方 `Game.GomokuSettle`（若在线则由 `PlayerActor` 串行更新积分/战绩并推 `GomokuGameOverPush` + `PlayerInfoPush`；若玩家已不在线或 Game 节点失联则直接回退 MongoDB 原子更新 `db_player`）-> 通知 `Center.GomokuRoomMgrActor` 销毁路由 -> 调用 `actor.Close()` 销毁房间 Actor。

---

## 8. 领域分层与 Go 编码硬性规范

1. **文件编码与格式**：所有源码/配置/文档统一 **UTF-8 无 BOM**、**LF（`\n`）** 换行（Windows `.bat` 可使用 CRLF）；所有 Go 代码必须符合 `gofmt`。
2. **模块唯一启动入口**：`common`、`portal`、`game`、`center`、`room` 根目录仅保留唯一的 `xxx_start.go`（如 `game_start.go`），负责组装本模块依赖、注册 Actor/RPC/HTTP/WS Handler 并接入统一 `Lifecycle`。
3. **业务领域标准分层（`modules/<领域>/`）**：
   - 领域根包仅暴露唯一的 `XxxService`（`<领域>_service.go`）作为跨领域调用入口；
   - 子功能拆分在 `manager/` 下（`XxxManager`）；纯业务数据结构（如 `GomokuBoard`）放 `model/`；客户端请求入口放 `handler/`（单请求单文件 `msg_xxx_handler.go`）；HTTP 接口放 `controller/`；
   - **Actor 独立 `actor/` 三文件规范**：凡包含 Actor 的业务领域，必须在 `modules/<领域>/actor/` 下具备成套 3 个文件：
     - `xxx_actor.go`（定义类型别名 `type XxxActor = actor.Actor[XxxActorID, *XxxActorState]` 与职责注释）
     - `xxx_actor_id.go`（定义 `XxxActorID` 及 `String()`）
     - `xxx_actor_state.go`（定义 `XxxActorState`）
   - 各节点的 Actor 消息注册统一放在 `modules/actorhandler/`，每个 Actor 对应一个 `xxx_actor_handler.go`，注册块按 `玩家请求` / `非玩家请求` 分区注释，每条注册前单行注明 `// 功能：（来源 -> 目标）说明`。
   - **严格单向依赖**：`handler/`、`actorhandler/`、`controller/`、`rpc/` 均属于接口层，只能调用所属或目标领域的 `XxxService`，严禁直接引用其他领域的 `manager/`；同领域 `manager/` 可协作但禁止回调本领域 `XxxService`。
4. **命名与可读性**：
   - 变量/字段见名知意，避免无意义单字母或模糊缩写（如用 `playerBrief`、`mongoClient`、`roomNodeID`，避免 `p`、`c`、`res`、`kv` 等泛化短名；循环索引 `i` / 错误 `err` / `ctx` 按 Go 惯例保留）。
   - Map 字段采用 `<key>2<Value>Map` 或清晰语义命名（如 `playerID2RoomRouteMap`、`actorID2ActorMap`）。
   - Actor 邮箱内部同步处理方法统一以 `Handle<领域><动作>` 命名（如 `HandlePlayerMatchStart`、`HandleRoomMove`），与外部投递的 `RequestXxx` / `NotifyXxx` 明确区分。
   - 所有 `XxxService`、`XxxManager`、`XxxRpcImpl` 结构体及对外方法前均需编写清晰中文功能注释（`// 功能：...`）。
5. **脚本零绝对路径**：`deploy/start.bat`、`deploy/stop.bat`、`protobuf/导出协议.bat` 全部基于 `%~dp0` 相对路径解析，严禁硬编码任何本机绝对路径。
6. **Git 提交信息规范**：所有 `commit message` 统一使用简洁清晰的中文（如 `新增：`、`修复：`、`优化：`、`重构：`、`文档：` 前缀）。

---

## 9. 纯 Docker 编译、测试与集群部署规范

宿主机**无需安装 Go 工具链**，仅依赖本机已就绪的 `Docker` 与前端 `Node.js`：

1. **华为云 SWR 加速镜像**（统一在 `deploy/.env` 管理，禁止硬编码）：
   - `ETCD_IMAGE=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/quay.io/coreos/etcd:v3.5.17`（原生 Go 服务发现，轻量免 JDK）
   - `MONGODB_IMAGE=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/mongo:5.0.14-focal`
   - `GO_BUILDER_IMAGE=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/golang:1.24-alpine`（仅用于编译、跑 `go test` 与生成 Go Protobuf 代码）
   - `GAME_SERVER_IMAGE=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/alpine:3.20`（挂载静态 Go 二进制运行，不自建业务镜像）
2. **8 容器集群编排与多项目防冲突（`deploy/docker-compose.yml`）**：
   - 顶层显式声明 `name: simplegoactor`（防止与同机 `SimpleKtActor/deploy`、`SimpleJavaActor/deploy` 因目录同为 `deploy` 产生 Compose 项目名与容器覆盖冲突）。
   - `RPC_CONFIG_PORT_OFFSET=10000`，确保 etcd 向 Portal 注册的 Game 对外 WS 端口自动计算为 `30100` / `30101`，与宿主机端口映射严格一致，且与 `SimpleKtActor` / `SimpleJavaActor` 默认端口段完全错开：
     - 基础设施：`etcd`（宿主机 `42379` -> 容器 `2379`）、`mongodb`（宿主机 `47017` -> 容器 `37017`）
     - 业务节点：`portal`（宿主机 `30000` / `31000` -> 容器 `20000` / `21000`）、`game1`（`30100` / `31200` -> `20100` / `21200`）、`game2`（`30101` / `31201` -> `20101` / `21201`）、`center`（`31300` -> `21300`）、`room1`（`31400` -> `21400`）、`room2`（`31401` -> `21401`）
3. **构建缓存与一键脚本**：
   - `deploy/data/go-cache/`（`pkg/mod` 与 `go-build` 缓存）挂载进 `GO_BUILDER_IMAGE`，并配置 `GOPROXY=https://goproxy.cn,direct`，避免每次重复拉取依赖。
   - `deploy/start.bat`：① 容器内运行 `go test -race ./...`（或标准 `go test ./...`）验证 Actor 框架与核心规则 -> ② 容器内静态交叉编译 `gameserver` 到 `deploy/data/gameserver/bin/gameserver` 并同步 `config/default.yaml` -> ③ 按依赖顺序启动 `etcd` & `mongodb` -> 等待就绪 -> 启动 `center`、`room1`、`room2`、`game1`、`game2`、`portal`。
   - `deploy/stop.bat`：按业务逆序先发送 `SIGTERM` 优雅停止 `portal` -> `game1/2` -> `room1/2` -> `center`（确保 `PlayerActor` 优雅刷盘并释放账号占位），再停止 `mongodb` 与 `etcd`。
4. **客户端运行**：在 `client/` 目录执行 `npm install && npm run dev`，默认监听 `http://127.0.0.1:5190`（避开 `SimpleKtActor` / `SimpleJavaActor` 的 `5180` / `5173`，Vite 代理 `/game`、`/health` 到 `http://127.0.0.1:30000`），支持双开标签页/无痕窗口联机对战、测试断线重连与同账号跨服互踢。
