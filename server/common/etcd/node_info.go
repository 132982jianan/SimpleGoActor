package etcd

import (
	"fmt"
	"strings"
)

// NodeKind 分布式集群节点类型
type NodeKind string

const (
	NodeKindPortal NodeKind = "portal"
	NodeKindGame   NodeKind = "game"
	NodeKindCenter NodeKind = "center"
	NodeKindRoom   NodeKind = "room"
)

// ParseNodeKind 解析节点类型字符串
func ParseNodeKind(raw string) (NodeKind, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(NodeKindPortal):
		return NodeKindPortal, nil
	case string(NodeKindGame):
		return NodeKindGame, nil
	case string(NodeKindCenter):
		return NodeKindCenter, nil
	case string(NodeKindRoom):
		return NodeKindRoom, nil
	default:
		return "", fmt.Errorf("unknown node kind: %q", raw)
	}
}

// NodeInfo 注册在 etcd 中的节点元数据信息
type NodeInfo struct {
	Kind           NodeKind `json:"kind"`
	NodeID         int32    `json:"nodeId"`
	PrivateIP      string   `json:"privateIp"`
	PrivateRPCPort int32    `json:"privateRpcPort"`
	PublicIP       string   `json:"publicIp"`
	PublicWSPort   int32    `json:"publicWsPort"`
	PublicHTTPPort int32    `json:"publicHttpPort"`
	PortOffset     int32    `json:"portOffset"`
	StartInstant   int64    `json:"startInstant"`
	ProcessName    string   `json:"processName"`
}
