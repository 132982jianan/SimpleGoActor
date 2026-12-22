# SimpleGoActor

<p align="center">
  <strong>基于 Go 1.27.5 原生协程与无锁 MPSC 邮箱构建的一服一进程 SLG 分布式游戏服务端 & 2.5D Vue 3 完整全栈闭环</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?logo=go&logoColor=white" alt="Go 1.27.5" />
  <img src="https://img.shields.io/badge/Vue-3%20%2B%20Vite%20%2B%20TS-4FC08D?logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/RPC-gRPC%20%2B%20Protobuf-244C5A?logo=grpc&logoColor=white" alt="gRPC" />
  <img src="https://img.shields.io/badge/Discovery-etcd%20v3.5-419EDA?logo=etcd&logoColor=white" alt="etcd" />
  <img src="https://img.shields.io/badge/Database-MongoDB%205.0%20(Zero%20Redis)-47A248?logo=mongodb&logoColor=white" alt="MongoDB" />
  <img src="https://img.shields.io/badge/Config-Luban%204.11-F59E0B" alt="Luban 4.11" />
  <img src="https://img.shields.io/badge/Deploy-14--Container%20Docker%20Compose-2496ED?logo=docker&logoColor=white" alt="Docker Compose" />
</p>

`SimpleGoActor` 是一个聚焦 **SLG 分布式服务端工程实践** 的 Go 全栈项目：采用 **一服一进程（内城 + 600×600 大地图合一）+ 4 节点一致性分片独立联盟服 + 独立跨服协调服 + 同构跨服切服（永久迁服与 KvK 跨服战场）** 架构，底层基于自研无锁 MPSC 邮箱组合式 Go Actor 框架、三层严格逻辑分库 MongoDB（零 Redis）、etcd v3 服务发现、Luban 4.11.0 策划表管线与 2.5D 无极缩放 Vue 3 前端，实现开箱即用的 14 容器 SLG 完整游戏闭环。

> [!IMPORTANT]
> ### 🔥 欢迎加入技术交流 QQ 群
>
> [![点击一键加入 QQ 交流群](https://img.shields.io/badge/%E7%82%B9%E5%87%BB%E4%B8%80%E9%94%AE%E5%8A%A0%E5%85%A5%20QQ%20%E4%BA%A4%E6%B5%81%E7%BE%A4-1134247984-FF5722?style=for-the-badge&logo=qq&logoColor=white&labelColor=12B7F5)](https://qm.qq.com/q/JaZyZ28ywW)
> &nbsp;
> ![作者 QQ](https://img.shields.io/badge/%E4%BD%9C%E8%80%85%20QQ-1072772483-24292F?style=for-the-badge&logo=qq&logoColor=white&labelColor=EB1923)
>
> - **官方 QQ 交流群**：**[👉 点击这里一键加入「SimpleKtActor分布式游戏服务器」（群号：`1134247984`）](https://qm.qq.com/q/JaZyZ28ywW)**
> - **作者 QQ**：**`1072772483`**（欢迎交流游戏服务端架构、Actor 模型设计与本地部署问题）

---

## 核心架构特性

- **一服一进程同构架构（4 类节点，14 容器集群）**：
  - `portal`（`30000`）：直连选服网关 `/api/sectors?account=xxx`（默认 1~5 服）+ GM 调试控制台 `/api/gm/*`。
  - `game1` ~ `game5`（S1~S5 `30100`~`30104`）/ `game1001`（KvK 战场 `30105`）：完全同构的 `gameserver` 进程，内城养成与 600×600 大地图合一，进 KvK 后在 `game1001` 进程内零 RPC 运行。
  - `alliance1` ~ `alliance4`（`31400`~`31403`）：4 节点独立联盟服集群，独占 `simplegoactor_alliance` 库，按 `sectorId` 确定性一致性分片路由，独立拆分 `alliancemgr`（`AllianceMgrActor`）与 `alliance`（`AllianceActor`）双包，支持向玩家当前所在服（含 S1001）主动推送帮助减时与科技升级。
  - `center`（`31300`）：KvK 5 阶段赛程编排与每批 50 人防雪崩返乡、跨服战报/侦查/采集/系统邮件、跨服/联盟聊天、KvK 内存跳表三榜与分布式逻辑时钟 `GameClock`。
- **大地图 4 级 Actor 并发模型与《万龙觉醒》风格 1Hz 实时战斗**：
  - `SlgWorldCoordActor` 协调 **6×6 = 36 个并行 `SlgRegionActor`**，支持确定性河流/桥梁/山脉 A* 寻路、2Hz 移动、跨 Region 无锁异步 Handover、双维度 AOI（实体 20×20 桶 + DDA 穿格行军线）。
  - 独立 `SlgRallyActor`（联盟集结）与 `SlgBattleActor`（2Hz 空间追击拉扯 + 1Hz 技能/Effect/Buff 结算 + 远程弓法射程风筝 + 怒气大招 + 实时战拍帧推送与战报邮件）。
- **严格三层逻辑分库（零 Redis）**：
  - `simplegoactor_global` / `simplegoactor_alliance` / `simplegoactor_s1~s5 / s1001` 按进程角色隔离集合句柄；排行榜使用 Go 内存跳表（`common/datastructure/skiplist`）+ MongoDB 定时刷盘。
- **LF 同构跨服切服引擎**：
  - 支持 **1~5 服间永久迁服** 与 **1~5 服 ↔ S1001 KvK 进出**（含原服 `CROSS_WAR_SHADOW` 虚影免战保护、一次性 30 秒 `transferToken` 与前端穿云自动无缝重连）。
- **2.5D Vue 3 无极缩放前端**：
  - 7 层等距 Canvas 渲染器（38 张美术精灵、连续指数阻尼缩放、穿云宏观沙盘、6 种流动行军线、1Hz 战斗血条/怒气/弹道/AoE/飘字），内置内城、英雄编队、联盟、集结/王座/兽潮、迁服、KvK、背包、邮箱战报、跳表排行、三频道聊天与 GM 调试抽屉。

---

## 快速启动（纯 Docker，宿主机无需安装 Go）

### 1. 一键编译、测试并拉起 14 容器 SLG 集群

```bat
deploy\start.bat
```

启动完成后可通过以下地址验证集群：
- 集群健康检查：`http://127.0.0.1:30000/health`
- 账号选服路由：`http://127.0.0.1:30000/api/sectors?account=alice`
- 集群实时指标：`http://127.0.0.1:30000/api/gm/cluster/status`

### 2. 启动 Vue 3 2.5D SLG 客户端

```bash
cd client
npm install
npm run dev
```

浏览器访问 `http://127.0.0.1:5190`，可打开多个标签页分别登录 `alice`（1服）与 `bob`（2服），点击底部 **🛠️ GM** 面板一键发放资源/兵力、快进集群逻辑时钟或推进 KvK 至激战期体验全部跨服闭环。

### 3. 优雅停服

```bat
deploy\stop.bat
```

---

## 协议与策划表导出

- **修改策划表后导出**（需本机 .NET 8 Runtime）：运行 `excel\导出配置.bat`
- **修改 Protobuf 后导出**（Docker 内生成 Go `.pb.go` + 本地生成前端 TS/JS）：运行 `protobuf\导出协议.bat`

---

## 详细架构设计文档

完整设计、状态机与协议清单请参阅 [biz/02_一服一进程SLG分布式服务端架构设计.md](biz/02_一服一进程SLG分布式服务端架构设计.md) 与 [AGENTS.md](AGENTS.md)。
