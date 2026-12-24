package etcd

import (
	"fmt"
	"strings"
)

// NodeKind 分布式集群节点类型（一服一进程 SLG 五类节点：portal / game / alliance / center / insight）
type NodeKind string

const (
	NodeKindPortal   NodeKind = "portal"   //入口与选服路由节点类型
	NodeKindGame     NodeKind = "game"     //一服一进程 SLG 游戏逻辑服节点类型（含常规服与 KvK 服）
	NodeKindAlliance NodeKind = "alliance" //独立水平分片联盟服节点类型
	NodeKindCenter   NodeKind = "center"   //跨服协调、全局邮件、跨服排行与逻辑时钟中心服节点类型
	NodeKindInsight  NodeKind = "insight"  //运维后台与 etcd 可视化管理节点类型
)

/*
功能: ParseNodeKind 解析节点类型字符串
*/
func ParseNodeKind(raw string) (NodeKind, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(NodeKindPortal):
		return NodeKindPortal, nil
	case string(NodeKindGame):
		return NodeKindGame, nil
	case string(NodeKindAlliance):
		return NodeKindAlliance, nil
	case string(NodeKindCenter):
		return NodeKindCenter, nil
	case string(NodeKindInsight):
		return NodeKindInsight, nil
	default:
		return "", fmt.Errorf("unknown node kind: %q", raw)
	}
}

/*
注册在 etcd 中的节点元数据信息
*/
type NodeInfo struct {
	Kind           NodeKind `json:"kind"`           //节点类型或对象分类标识
	NodeID         int32    `json:"nodeId"`         // 实例端口槽位 ID（1/2/3）
	ServerID       int32    `json:"serverId"`       // 业务服号（game: 1/2/1001，其他节点等于 NodeID）
	ServerMode     string   `json:"serverMode"`     // normal / kvk
	PrivateIP      string   `json:"privateIp"`      //集群内网 RPC 通信 IP 或容器主机名
	PrivateRPCPort int32    `json:"privateRpcPort"` //节点内部 gRPC 监听端口
	PublicIP       string   `json:"publicIp"`       //面向客户端展示的公网或宿主机访问 IP
	PublicWSPort   int32    `json:"publicWsPort"`   //Game 节点对外 WebSocket 监听端口
	PublicHTTPPort int32    `json:"publicHttpPort"` //节点对外 HTTP 监听端口
	PortOffset     int32    `json:"portOffset"`     //宿主机统一端口偏移量（默认 10000）
	StartInstant   int64    `json:"startInstant"`   //服务进程启动时刻
	ProcessName    string   `json:"processName"`    //当前服务进程逻辑名称
}

/*
功能: RoutingID 返回节点在服务发现与 RPC 连接池中的唯一路由 ID 对于 game 节点使用业务服号 ServerID（如 1 / 2 / 1001），其他节点使用 NodeID。
*/
func (nodeInfo NodeInfo) RoutingID() int32 {
	if nodeInfo.Kind == NodeKindGame && nodeInfo.ServerID > 0 {
		return nodeInfo.ServerID
	}
	return nodeInfo.NodeID
}

/*
功能: PublicWSURL 返回对外暴露的 WebSocket 地址
*/
func (nodeInfo NodeInfo) PublicWSURL() string {
	return fmt.Sprintf("ws://%s:%d/ws", nodeInfo.PublicIP, nodeInfo.PublicWSPort)
}
