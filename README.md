# SimpleGoActor

<p align="center">
  <strong>基于 Go 原生协程与无锁 MPSC 邮箱构建的分布式组合式 Actor 游戏服务端架构 & 经典五子棋完整闭环</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white" alt="Go 1.24" />
  <img src="https://img.shields.io/badge/Vue-3%20%2B%20Vite%20%2B%20TS-4FC08D?logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/RPC-gRPC%20%2B%20Protobuf-244C5A?logo=grpc&logoColor=white" alt="gRPC" />
  <img src="https://img.shields.io/badge/Discovery-etcd%20v3.5-419EDA?logo=etcd&logoColor=white" alt="etcd" />
  <img src="https://img.shields.io/badge/Database-MongoDB%205.0-47A248?logo=mongodb&logoColor=white" alt="MongoDB" />
  <img src="https://img.shields.io/badge/Deploy-Docker%20Compose-2496ED?logo=docker&logoColor=white" alt="Docker Compose" />
</p>

`SimpleGoActor` 是一个面向分布式游戏服务端工程实践的开源项目：采用 **Go 1.24 原生 goroutine + 无锁 MPSC 无界邮箱 + 组合式泛型 Actor 模型**，聚焦落地 **经典五子棋** 单一完整业务闭环（涵盖入口轮询、RSA/AES 全帧加密 WebSocket、MongoDB 原子占位与跨服互踢、豆子经济与无锁扣退、上海时区每日领豆、全局 FIFO 匹配、15×15 对弈、纯内存跨节点断线重连与离线兜底结算），剥离冗余外围系统，让架构脉络与并发模型一目了然。

---

## 运行效果展示

### 1. 服务端 8 容器分布式集群（极低内存占用）

整套集群包含 `portal`、`game1`、`game2`、`center`、`room1`、`room2`、`etcd`、`mongodb` 共 **8 个容器**：单个 Go 业务节点内存仅 **6.7 MB ~ 7.9 MB**，全集群总内存仅约 **121 MB**。

![服务端 8 容器集群运行效果](docs/images/preview-server.png)

### 2. 客户端完整交互闭环

#### 登录入口（Portal 网关轮询 + RSA/AES 加密握手）

<p align="center">
  <img src="docs/images/preview-login.jpg" alt="登录界面" width="380" />
</p>

#### 游戏大厅（玩家档案 / 每日领豆 / 全局实时匹配）

![游戏大厅界面](docs/images/preview-lobby.jpg)

#### 15×15 经典五子棋对弈（在线状态同步 / 求和认输 / 纯内存断线重连）

![五子棋对弈界面](docs/images/preview-room.jpg)

---

## 核心特性

- **组合式无锁 Go Actor 框架**：
  - 基于 Vyukov 无锁链表（`sync/atomic.Pointer`）+ `chan struct{}` 唤醒信号实现 **无锁 MPSC 无界邮箱**，多生产者永不阻塞、永不丢消息。
  - 每个 `Actor[ID, State]` 由唯一 `goroutine` 串行消费邮箱，对自身状态的读写天然线程安全，**业务层零分布式锁、零互斥锁**。
  - `ActorGroup` 内置 **关闭窗口竞态防护**（旧实例 `OnClose` 未完成前，新 `Spawn` 自动等待其退出后再创建），支持优雅停服排空刷盘与 `panic` 隔离恢复。
- **极简业务开发体验**：
  - 泛型类型推断一行注册 Actor 消息处理器，单向依赖分层清晰。
  - 客户端 Handler 采用 `func init()` 自注册 + `singleton.Get[T]()` 依赖获取，业务签名仅关注 `(actor, request)`。
  - 框架层 `Cluster`（64 分片保序异步 `PostLane` + 健康节点连接池）与业务彻底解耦；跨服 RPC 通过 Go 接口方法表达式实现 **零 `context.Context`、零闭包** 调用。
- **完整分布式一致性与游戏闭环**：
  - **加密长连接网关**：`varint32` 分帧 + 首帧 `RSA/ECB/PKCS1Padding` 密钥交换 + 后续 `AES-128/ECB/PKCS5Padding` 全帧加密 + Protobuf。
  - **跨服账号互踢**：`db_account` 原子占位 + 同服/跨服 `Cluster.CallGame` 实时踢人 + 失联节点超时自动抢占。
  - **无锁资金守恒**：匹配前在 `PlayerActor` 串行校验并预扣 50 豆；入队失败原地回滚；主动取消或掉线取消仅在 `Center.GomokuMatchActor` 确认移出后才退还，杜绝“既退豆又开房”竞态。
  - **纯内存断线重连**：对局纯内存运行于 `Room.GomokuRoomActor`，掉线不判负、不毁房；刷新重连（即使路由到另一台 `Game` 节点）自动查 `Center` 恢复路由并下发全量棋盘快照续弈。
  - **离线兜底结算**：终局优先先清理 `Center` 路由再回调在线 `PlayerActor` 串行结算；玩家已离线或节点不可达时直接回退 MongoDB 原子更新战绩与积分。
- **纯 Docker 零环境依赖**：
  - 宿主机无需安装 Go 或 JDK，单条命令即可在 Docker 容器内完成 `go vet`、`go test`、静态交叉编译并拉起 8 容器集群。

---

## 极简代码风格一览

### 1. 泛型类型推断一行注册 Actor 处理器

```go
// server/room/modules/actorhandler/gomoku_room_actor_handler.go
func RegisterGomokuRoomActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	roomService := singleton.Get[*gomoku.GomokuRoomService]()

	// 功能：（RoomRpc -> GomokuRoomActor）玩家落子并判定五连/满盘和棋
	actor.ProtoRequest(actorManager, roomService.HandleRoomMove)
	// 功能：（CenterRpc -> GomokuRoomActor）匹配成局创建五子棋纯内存对局房间
	actor.ProtoSpawn(actorManager, roomService.HandleRoomCreate)
}
```

### 2. 双参自注册客户端请求处理器

```go
// server/game/modules/session/handler/msg_heart_handler.go
func init() {
	network.RegisterClientRequest(clientpb.MsgId_HEART_REQ, handleHeartReq)
}

// 功能：（Client -> SessionActor）处理客户端心跳请求
func handleHeartReq(sessionActor *sessionactor.SessionActor, request *clientpb.HeartReq) {
	singleton.Get[*session.SessionService]().HandleHeartBeat(sessionActor, request)
}
```

### 3. 零 `ctx`、零闭包的强类型跨服 RPC 调用

```go
// 同步调用指定 Room 节点落子
roomMoveAnswer, err := rpc.CallGomokuRoom(
	playerActor.State.RoomNodeID,
	rpcpb.GomokuRoomRpcServiceClient.PlayerMove,
	&rpcpb.RoomPlayerMoveAsk{
		RoomId:   playerActor.State.RoomID,
		PlayerId: playerActor.State.Player.PlayerID,
		Row:      request.GetRow(),
		Col:      request.GetCol(),
	},
)

// 64 分片保序异步向指定 Game 节点推送消息（不阻塞当前 Actor）
rpc.PostGame(gameNodeID, rpcpb.GameRpcServiceClient.PushClientMsg, pushAsk)
```

---

## 系统架构与节点拓扑

```mermaid
flowchart LR
    Client["Vue 3 客户端<br/>RSA/AES + Protobuf"]

    subgraph Cluster["SimpleGoActor 分布式集群（Go 单一二进制 gameserver）"]
        Portal["portal (HTTP :30000)<br/>网关轮询入口"]
        Game1["game1 (WS :30100)<br/>Session / Account / PlayerActor"]
        Game2["game2 (WS :30101)<br/>Session / Account / PlayerActor"]
        Center["center (gRPC :31300)<br/>GomokuMatch / GomokuRoomMgrActor"]
        Room1["room1 (gRPC :31400)<br/>GomokuRoomActor"]
        Room2["room2 (gRPC :31401)<br/>GomokuRoomActor"]
    end

    subgraph Infra["基础设施"]
        Etcd[("etcd v3.5<br/>Lease 注册 / Watch 发现")]
        Mongo[("MongoDB 5.0<br/>db_account / db_player / db_id_seq")]
    end

    Client -- "1. GET /game" --> Portal
    Client -- "2. 加密 WebSocket" --> Game1
    Client -- "2. 加密 WebSocket" --> Game2
    Game1 <-- "gRPC" --> Center
    Game2 <-- "gRPC" --> Center
    Game1 <-- "gRPC" --> Room1
    Game2 <-- "gRPC" --> Room2
    Center <-- "gRPC 建房/销毁" --> Room1
    Center <-- "gRPC 建房/销毁" --> Room2
    Cluster -. "服务注册与发现" .- Etcd
    Game1 & Game2 & Center & Room1 & Room2 -. "主档/占位/自增ID" .- Mongo
```

| 节点类型 | 默认实例数 | 容器对外端口 | 宿主机映射端口（`+10000` 偏移） | 宿主机 gRPC 端口 | 核心职责与承载 Actor |
| --- | :---: | :---: | :---: | :---: | --- |
| `portal` | 1 | HTTP `20000` | `30000` | `31000` | 集群就绪后轮询返回健康 `game` 节点的公网 IP 与 WS 端口 |
| `game` | 2 | WS `20100` / `20101` | `30100` / `30101` | `31200` / `31201` | WS 加密接入、跨服互踢、玩家主档/豆子/每日领豆；承载 `SessionActor`、`AccountActor`、`PlayerActor` |
| `center` | 1 | — | — | `31300` | 全局 FIFO 匹配、纯内存房间路由表；承载 `GomokuMatchActor`、`GomokuRoomMgrActor` |
| `room` | 2 | — | — | `31400` / `31401` | 15×15 纯内存对局引擎与胜负和结算；承载 `GomokuRoomActor` |
| `etcd` | 1 | `2379` | `42379` | — | 临时租约注册、KeepAlive 续约与 Prefix Watch 节点订阅 |
| `mongodb` | 1 | `37017` | `47017` | — | `db_account`、`db_player`、`db_id_seq` 持久化 |

---

## 目录结构

```text
SimpleGoActor/
├── README.md                         # 项目说明文档
├── AGENTS.md                         # 完整架构共识、Actor 模型与编码规范
├── docs/images/                      # 运行效果截图
├── excel/                            # Luban 4.11.0 游戏配置表与一键导出脚本（GlobalConfig.xlsx）
├── protobuf/                         # 全链路 Protobuf 协议定义与导出脚本
│   ├── client/                       # 客户端 <-> Game 业务协议（Req 奇数、Resp/Push 偶数）
│   ├── rpc/                          # 节点间 gRPC 与 Actor 内部协议（Ask / Answer）
│   └── 导出协议.bat                   # Docker 生成 Go .pb.go + 前端静态 JS/TS
├── server/                           # Go 1.24 单模块多包服务端工程
│   ├── server/main.go                # 统一入口（--kind / --id / --config）
│   ├── config/                       # 节点部署配置 default.yaml 与 Luban 导出 JSON（config/json/）
│   ├── common/                       # 公共基础设施（actor / rpc / etcd / mongo / db / id / xls / config / crypto / singleton / lifecycle）
│   ├── portal/                       # Portal 入口服
│   ├── game/                         # Game 逻辑服（session / account / player / gomoku / network）
│   ├── center/                       # Center 中心服（gomokumatch / gomokuroommgr）
│   └── room/                         # Room 对局服（gomoku）
├── client/                           # Vue 3 + Vite + TypeScript + Pinia 游戏客户端
└── deploy/                           # 8 容器 Docker Compose 编排与一键启停脚本
    ├── docker-compose.yml            # 显式 name: simplegoactor，避免同机项目冲突
    ├── .env.example                  # 华为云 SWR 加速镜像与端口模板
    ├── start.bat                     # 容器内测试编译 + 按依赖顺序拉起 8 容器
    └── stop.bat                      # 按业务逆序优雅停服（确保玩家刷盘完成）
```

---

## 快速开始

### 前置依赖

- **Docker**（Windows 推荐 Docker Desktop，支持 `docker compose`）—— 宿主机**无需安装 Go 或 JDK**
- **Node.js 18+** —— 用于本地启动 Vue 3 五子棋客户端

### 1. 一键编译、测试并启动 8 容器服务端

在仓库根目录或直接双击运行：

```bat
deploy\start.bat
```

脚本会自动执行：
1. 若缺少 `deploy\.env`，自动从 `deploy\.env.example` 复制（内置华为云 SWR 加速镜像源）；
2. 在 `golang:1.24-alpine` 容器内执行 `go vet ./...`、`go test -v ./...` 并静态交叉编译 Linux `amd64` 单一二进制 `gameserver`；
3. 按依赖顺序先启动 `etcd` + `mongodb` 并等待健康检查通过，再启动 `center`、`room1`、`room2`、`game1`、`game2`、`portal`。

> 自动化/CI 调用时可附加 `--no-pause` 参数跳过结尾按键暂停：`deploy\start.bat --no-pause`。

### 2. 启动前端五子棋客户端

```bat
cd client
npm install
npm run dev
```

浏览器访问 `http://127.0.0.1:5190`（Vite 已自动将 `/game`、`/health` 代理至 `http://127.0.0.1:30000`）。

### 3. 推荐联机体验流程

建议同时打开 **两个浏览器标签页**（分别使用快捷账号 `player_a` 和 `player_b` 登录）：

1. **多网关负载**：观察大厅右上角网关端口（`30100` / `30101`），验证 Portal 轮询分发。
2. **每日领豆**：点击“领取 200 欢乐豆”，验证上海时区自然日幂等校验。
3. **无锁匹配与退豆**：单人点击“开始匹配”预扣 `50` 豆，点击“取消匹配”验证经 Center 确认移出后退还 `50` 豆。
4. **跨节点对弈**：双账号同时点击匹配进入 15×15 棋盘，体验落子、五连判胜、发起/回应求和、主动认输及积分结算（胜 `+10` / 负 `-10` 最低 `0` / 和 `±0`）。
5. **纯内存断线重连**：对局中途直接关闭或刷新其中一个标签页，对手实时收到离线提示且棋局不中断；重新登录同账号后（即便被路由到另一台 Game 节点）自动拉回棋盘并恢复完整快照。
6. **跨服账号互踢**：在第三个标签页登录已在线的 `player_a`，旧连接立即收到异地登录提示并断开。

### 4. 优雅停止服务端集群

```bat
deploy\stop.bat
```

脚本按 `portal` -> `game1 / game2`（等待 `PlayerActor` 刷盘并释放账号占位） -> `room1 / room2 / center` -> `mongodb / etcd` 的依赖逆序优雅关闭。

### 5. 修改 `.proto` 后重新导出协议

```bat
protobuf\导出协议.bat
```

将在 Docker 容器内自动生成 Go `clientpb` / `rpcpb` 代码，并同步刷新前端 `client/src/proto/clientProto.js` 与 `clientProto.d.ts`。

---

## 玩法参数配置

可在 [`server/config/default.yaml`](server/config/default.yaml) 中调整默认数值（执行 `deploy\start.bat` 时会自动同步至挂载目录）：

```yaml
gomoku:
  initBeans: 1000         # 新角色初始欢乐豆
  initScore: 1000         # 新角色初始积分
  dailyClaimBeans: 200    # 每日领豆数量（按 Asia/Shanghai 自然日重置）
  matchEntryFee: 50       # 匹配入场豆消耗
  winScoreDelta: 10       # 胜局积分增量
  loseScoreDelta: -10     # 负局积分减量（最低扣至 0）
```

---

## 进阶文档

关于完整架构约定、Actor 死锁红线、Protobuf 命名与分帧加密细节、领域分层规范，请参阅 [`AGENTS.md`](AGENTS.md)。

---

## License

本项目以开源学习与工程实践为目的，欢迎 Star、Fork 与 Issue 交流。
