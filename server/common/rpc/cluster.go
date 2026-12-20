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
	"simplegoactor/server/common/etcd"
)

const postLaneCount = 64

type postTask struct {
	label string
	run   func(ctx context.Context)
}

type postLane struct {
	mailbox *actor.UnboundedMailbox[postTask]
	doneCh  chan struct{}
}

// Cluster 跨进程 gRPC 框架层通用门面（零业务依赖）
// - CallNode / CallAny：同步等待远端返回（自动附加默认超时）
// - PostNode / PostAny：通过 64 分片无锁串行通道池按目标节点保序异步投递，绝不阻塞调用方 Actor，且停服时优雅排空在途投递。
type Cluster struct {
	subscriber     *NodeSubscriber
	defaultTimeout time.Duration
	lanes          [postLaneCount]*postLane
	closing        atomic.Bool
	workerGroup    sync.WaitGroup
}

// NewCluster 创建框架层跨进程通信门面
func NewCluster(subscriber *NodeSubscriber, callTimeoutSec int) *Cluster {
	if callTimeoutSec <= 0 {
		callTimeoutSec = 10
	}
	return &Cluster{
		subscriber:     subscriber,
		defaultTimeout: time.Duration(callTimeoutSec) * time.Second,
	}
}

// Name 返回服务名称
func (cluster *Cluster) Name() string {
	return "Cluster"
}

// Init 初始化 64 分片异步投递通道池
func (cluster *Cluster) Init(_ context.Context) error {
	for i := 0; i < postLaneCount; i++ {
		cluster.lanes[i] = &postLane{
			mailbox: actor.NewUnboundedMailbox[postTask](),
			doneCh:  make(chan struct{}),
		}
	}
	return nil
}

// Start 启动 64 个分片串行消费 goroutine
func (cluster *Cluster) Start(_ context.Context) error {
	for i := 0; i < postLaneCount; i++ {
		lane := cluster.lanes[i]
		cluster.workerGroup.Add(1)
		go cluster.runLane(lane)
	}
	return nil
}

// Stop 关闭投递入口并在关闭 gRPC 连接池前尽量排空所有在途异步 Post
func (cluster *Cluster) Stop(ctx context.Context) error {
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
	case <-ctx.Done():
	}
	return nil
}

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
	postCtx, cancel := context.WithTimeout(context.Background(), cluster.defaultTimeout)
	defer cancel()
	task.run(postCtx)
}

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

func (cluster *Cluster) ensureTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		return context.WithTimeout(context.Background(), cluster.defaultTimeout)
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, cluster.defaultTimeout)
}

// PostAsync 向指定分片键投递异步保序任务（绝不阻塞调用方 Actor）
func (cluster *Cluster) PostAsync(label string, task func(ctx context.Context)) {
	cluster.enqueueLane(label, postTask{label: label, run: task})
}

// PickHealthyNode 轮询选取指定 NodeKind 的一个健康节点元数据
func (cluster *Cluster) PickHealthyNode(nodeKind etcd.NodeKind) (etcd.NodeInfo, error) {
	return cluster.subscriber.PickHealthyNodeInfo(nodeKind)
}

// HasHealthyNodes 检查给定全部 NodeKind 是否均存在至少一个健康在线节点
func (cluster *Cluster) HasHealthyNodes(nodeKinds ...etcd.NodeKind) bool {
	for _, nodeKind := range nodeKinds {
		if len(cluster.subscriber.ListHealthyNodes(nodeKind)) == 0 {
			return false
		}
	}
	return true
}

// CallNode 向指定 (NodeKind, NodeID) 发起强类型同步 gRPC 调用
func CallNode[Client any, Resp any](
	ctx context.Context,
	cluster *Cluster,
	nodeKind etcd.NodeKind,
	nodeID int32,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(callCtx context.Context, client Client) (Resp, error),
) (Resp, error) {
	var zero Resp
	grpcConn, err := cluster.subscriber.GetConn(nodeKind, nodeID)
	if err != nil {
		return zero, err
	}
	callCtx, cancel := cluster.ensureTimeout(ctx)
	defer cancel()
	return invoke(callCtx, newClient(grpcConn))
}

// CallAny 轮询选取指定 NodeKind 的健康节点发起强类型同步 gRPC 调用
func CallAny[Client any, Resp any](
	ctx context.Context,
	cluster *Cluster,
	nodeKind etcd.NodeKind,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(callCtx context.Context, client Client) (Resp, error),
) (Resp, error) {
	var zero Resp
	_, grpcConn, err := cluster.subscriber.PickConn(nodeKind)
	if err != nil {
		return zero, err
	}
	callCtx, cancel := cluster.ensureTimeout(ctx)
	defer cancel()
	return invoke(callCtx, newClient(grpcConn))
}

// PostNode 向指定 (NodeKind, NodeID) 发起保序异步 fire-and-forget gRPC 投递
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
		run: func(postCtx context.Context) {
			grpcConn, err := cluster.subscriber.GetConn(nodeKind, nodeID)
			if err != nil {
				slog.Warn("cluster post node skipped: node unavailable",
					"label", label,
					"kind", nodeKind,
					"nodeId", nodeID,
					"error", err,
				)
				return
			}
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

// PostAny 轮询选取指定 NodeKind 的健康节点发起异步 fire-and-forget gRPC 投递
func PostAny[Client any](
	cluster *Cluster,
	label string,
	nodeKind etcd.NodeKind,
	newClient func(grpc.ClientConnInterface) Client,
	invoke func(postCtx context.Context, client Client) error,
) {
	cluster.enqueueLane(string(nodeKind)+":"+label, postTask{
		label: label,
		run: func(postCtx context.Context) {
			nodeInfo, grpcConn, err := cluster.subscriber.PickConn(nodeKind)
			if err != nil {
				slog.Warn("cluster post any skipped: no healthy node",
					"label", label,
					"kind", nodeKind,
					"error", err,
				)
				return
			}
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
