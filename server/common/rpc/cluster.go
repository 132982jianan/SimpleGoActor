package rpc

import (
	"context"
	"hash/fnv"
	"log/slog"
	"runtime/debug"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
)

const postLaneCount = 64

/*
异步保序 RPC 投递任务单元
*/
type postTask struct {
	label string //异步 RPC 任务日志标识标签
	run   func() //异步通道执行的具体闭包任务函数
}

/*
异步保序 RPC 的单分片串行消费队列通道
*/
type postLane struct {
	mailbox *actor.UnboundedMailbox[postTask] //Actor 专属无锁 MPSC 无界消息邮箱指针
	doneCh  chan struct{}                     //后台任务或协程退出完成信号通道
}

/*
跨进程 gRPC 框架层通用门面（零业务依赖） - CallNode / CallAny：同步等待远端返回（自动附加默认超时） - PostNode / PostAny：通过 64 分片无锁串行通道池按目标节点保序异步投递，绝不阻塞调用方 Actor，且停服时优雅排空在途投递。
*/
type Cluster struct {
	nodeSubscriber *NodeSubscriber `inject:""` //维护集群健康节点列表与复用的 gRPC 长连接池

	defaultTimeout time.Duration            //跨进程 gRPC 出站调用默认超时时间
	lanes          [postLaneCount]*postLane //固定 64 分片保序异步 RPC 消费通道数组
	closing        atomic.Bool              //标记优雅停服流程是否已进入关闭阶段
	workerGroup    sync.WaitGroup           //等待后台工作协程优雅退出的 WaitGroup
}

/*
功能: Name 返回服务名称
*/
func (cluster *Cluster) Name() string {
	return "Cluster"
}

/*
功能: Order 返回跨进程 RPC 门面启动优先级（在 NodeSubscriber 之后启动、在业务服务之后关闭）
*/
func (cluster *Cluster) Order() int {
	return di.OrderCluster
}

/*
功能: Init 读取超时配置、初始化 64 分片异步投递通道池并绑定全局快捷调用句柄
*/
func (cluster *Cluster) Init() error {
	callTimeoutSec := int(config.Global().RpcCallTimeoutSec)
	if callTimeoutSec <= 0 {
		callTimeoutSec = 10
	}
	cluster.defaultTimeout = time.Duration(callTimeoutSec) * time.Second
	for i := 0; i < postLaneCount; i++ {
		cluster.lanes[i] = &postLane{
			mailbox: actor.NewUnboundedMailbox[postTask](),
			doneCh:  make(chan struct{}),
		}
	}
	setDefaultCluster(cluster)
	return nil
}

/*
功能: Start 启动 64 个分片串行消费 goroutine
*/
func (cluster *Cluster) Start() error {
	for i := 0; i < postLaneCount; i++ {
		lane := cluster.lanes[i]
		cluster.workerGroup.Add(1)
		go cluster.runLane(lane)
	}
	return nil
}

/*
功能: Stop 关闭投递入口并在关闭 gRPC 连接池前尽量排空所有在途异步 Post
*/
func (cluster *Cluster) Stop() error {
	if !cluster.closing.CompareAndSwap(false, true) {
		return nil
	}
	for i := 0; i < postLaneCount; i++ {
		if cluster.lanes[i] != nil {
			cluster.lanes[i].mailbox.Close()
		}
	}

	drainedCh := make(chan struct{})
	go func() {
		cluster.workerGroup.Wait()
		close(drainedCh)
	}()

	drainTimer := time.NewTimer(3 * time.Second)
	defer drainTimer.Stop()

	select {
	case <-drainedCh:
	case <-drainTimer.C:
		slog.Warn("cluster post lanes drain timeout")
	}
	return nil
}

/*
功能: runLane 异步 RPC 单个保序通道的专属后台串行消费协程
*/
func (cluster *Cluster) runLane(lane *postLane) {
	defer func() {
		close(lane.doneCh)
		cluster.workerGroup.Done()
	}()

	for {
		task, ok := lane.mailbox.Pop()
		if ok {
			cluster.executePostTask(task)
			continue
		}
		if cluster.closing.Load() {
			for _, remainingTask := range lane.mailbox.Drain() {
				cluster.executePostTask(remainingTask)
			}
			return
		}
		<-lane.mailbox.Notify()
	}
}

/*
功能: executePostTask 安全执行单个异步 RPC 投递任务并捕获异常日志
*/
func (cluster *Cluster) executePostTask(task postTask) {
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("cluster post task panic recovered",
				"label", task.label,
				"panic", recovered,
				"stack", string(debug.Stack()),
			)
		}
	}()
	task.run()
}

/*
功能: enqueueLane 按分片键将异步 RPC 任务投递至固定保序消费通道
*/
func (cluster *Cluster) enqueueLane(shardKey string, task postTask) {
	if cluster.closing.Load() {
		return
	}
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(shardKey))
	lane := cluster.lanes[hasher.Sum32()%postLaneCount]
	if lane == nil {
		// 单元测试或未调用 Lifecycle.Start 时的安全兜底
		go cluster.executePostTask(task)
		return
	}
	lane.mailbox.Push(task)
}

/*
功能: newCallContext 构造带默认超时控制的 gRPC 出站调用上下文
*/
func (cluster *Cluster) newCallContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), cluster.defaultTimeout)
}

/*
功能: PostAsync 向指定分片键投递异步保序任务（绝不阻塞调用方 Actor）
*/
func (cluster *Cluster) PostAsync(label string, task func()) {
	cluster.enqueueLane(label, postTask{label: label, run: task})
}

/*
功能: PickHealthyNode 轮询选取指定 NodeKind 的一个健康节点元数据
*/
func (cluster *Cluster) PickHealthyNode(nodeKind etcd.NodeKind) (etcd.NodeInfo, error) {
	return cluster.nodeSubscriber.PickHealthyNodeInfo(nodeKind)
}

/*
功能: HasHealthyNodes 检查给定全部 NodeKind 是否均存在至少一个健康在线节点
*/
func (cluster *Cluster) HasHealthyNodes(nodeKinds ...etcd.NodeKind) bool {
	for _, nodeKind := range nodeKinds {
		if len(cluster.nodeSubscriber.ListHealthyNodes(nodeKind)) == 0 {
			return false
		}
	}
	return true
}

/*
功能: CallNode 向指定 (NodeKind, NodeID) 发起强类型同步 gRPC 调用
*/
func CallNode[Client any, Resp any](
	cluster *Cluster,
	nodeKind etcd.NodeKind,
	nodeID int32,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(callCtx context.Context, client Client) (Resp, error),
) (Resp, error) {
	var zero Resp
	grpcConn, err := cluster.nodeSubscriber.GetConn(nodeKind, nodeID)
	if err != nil {
		return zero, err
	}
	callCtx, cancel := cluster.newCallContext()
	defer cancel()
	return invoke(callCtx, newClient(grpcConn))
}

/*
功能: CallAny 轮询选取指定 NodeKind 的健康节点发起强类型同步 gRPC 调用
*/
func CallAny[Client any, Resp any](
	cluster *Cluster,
	nodeKind etcd.NodeKind,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(callCtx context.Context, client Client) (Resp, error),
) (Resp, error) {
	var zero Resp
	_, grpcConn, err := cluster.nodeSubscriber.PickConn(nodeKind)
	if err != nil {
		return zero, err
	}
	callCtx, cancel := cluster.newCallContext()
	defer cancel()
	return invoke(callCtx, newClient(grpcConn))
}

/*
功能: PostNode 向指定 (NodeKind, NodeID) 发起保序异步 fire-and-forget gRPC 投递
*/
func PostNode[Client any](
	cluster *Cluster,
	label string,
	nodeKind etcd.NodeKind,
	nodeID int32,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(postCtx context.Context, client Client) error,
) {
	shardKey := string(nodeKind) + ":" + strconv.FormatInt(int64(nodeID), 10)
	cluster.enqueueLane(shardKey, postTask{
		label: label,
		run: func() {
			grpcConn, err := cluster.nodeSubscriber.GetConn(nodeKind, nodeID)
			if err != nil {
				slog.Warn("cluster post node skipped: node unavailable",
					"label", label,
					"kind", nodeKind,
					"nodeId", nodeID,
					"error", err,
				)
				return
			}
			postCtx, cancel := cluster.newCallContext()
			defer cancel()
			if err := invoke(postCtx, newClient(grpcConn)); err != nil {
				slog.Warn("cluster post node rpc failed",
					"label", label,
					"kind", nodeKind,
					"nodeId", nodeID,
					"error", err,
				)
			}
		},
	})
}

/*
功能: PostAny 轮询选取指定 NodeKind 的健康节点发起异步 fire-and-forget gRPC 投递
*/
func PostAny[Client any](
	cluster *Cluster,
	label string,
	nodeKind etcd.NodeKind,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(postCtx context.Context, client Client) error,
) {
	cluster.enqueueLane(string(nodeKind)+":"+label, postTask{
		label: label,
		run: func() {
			nodeInfo, grpcConn, err := cluster.nodeSubscriber.PickConn(nodeKind)
			if err != nil {
				slog.Warn("cluster post any skipped: no healthy node",
					"label", label,
					"kind", nodeKind,
					"error", err,
				)
				return
			}
			postCtx, cancel := cluster.newCallContext()
			defer cancel()
			if err := invoke(postCtx, newClient(grpcConn)); err != nil {
				slog.Warn("cluster post any rpc failed",
					"label", label,
					"kind", nodeKind,
					"nodeId", nodeInfo.NodeID,
					"error", err,
				)
			}
		},
	})
}
