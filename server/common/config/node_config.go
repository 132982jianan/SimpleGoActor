package config

import (
	"fmt"
	"strings"
)

/*
节点角色、端口槽位 ID、业务服号 ServerID、运行模式与端口基准配置
*/
type NodeConfig struct {
	Kind                string `yaml:"kind"`                   //节点类型或对象分类标识
	ID                  int32  `yaml:"id"`                     //节点端口槽位唯一 ID
	ServerID            int32  `yaml:"server_id"`              //游戏服业务服号（1~5 或 1001）
	ServerMode          string `yaml:"server_mode"`            //游戏服运行模式（normal=常规服，kvk=跨服战场服）
	PrivateIP           string `yaml:"private_ip"`             //集群内网 RPC 通信 IP 或容器主机名
	PublicIP            string `yaml:"public_ip"`              //面向客户端展示的公网或宿主机访问 IP
	PortOffset          int32  `yaml:"port_offset"`            //宿主机统一端口偏移量（默认 10000）
	PortalBaseHTTPPort  int32  `yaml:"portal_base_http_port"`  //Portal 入口服基础 HTTP 监听端口
	PortalBaseRPCPort   int32  `yaml:"portal_base_rpc_port"`   //Portal 入口服基础 RPC 监听端口
	GameBaseWSPort      int32  `yaml:"game_base_ws_port"`      //Game 节点基础 WebSocket 对外端口
	GameBaseRPCPort     int32  `yaml:"game_base_rpc_port"`     //Game 节点基础 RPC 监听端口
	CenterBaseRPCPort   int32  `yaml:"center_base_rpc_port"`   //Center 跨服协调服基础 RPC 监听端口
	AllianceBaseRPCPort int32  `yaml:"alliance_base_rpc_port"` //独立联盟服基础 RPC 监听端口
	AllianceShardCount  int32  `yaml:"alliance_shard_count"`   //联盟服固定分片槽位数（必须为 2^n，对齐 LF modCount，默认 4）
	InsightBaseHTTPPort int32  `yaml:"insight_base_http_port"` //Insight 运维后台基础 HTTP 监听端口
	InsightBaseRPCPort  int32  `yaml:"insight_base_rpc_port"`  //Insight 运维后台基础 RPC 监听端口
}

/*
功能: EffectiveServerID 返回有效业务服号（未指定时回退等于槽位 ID）
*/
func (nodeConfig NodeConfig) EffectiveServerID() int32 {
	if nodeConfig.ServerID > 0 {
		return nodeConfig.ServerID
	}
	return nodeConfig.ID
}

/*
功能: IsKvkMode 返回当前 game 节点是否为 KvK 跨服战场模式
*/
func (nodeConfig NodeConfig) IsKvkMode() bool {
	return strings.EqualFold(strings.TrimSpace(nodeConfig.ServerMode), ServerModeKvk)
}

/*
功能: ListenRPCPort 计算当前节点内部 gRPC 监听端口：baseRpcPort + id - 1（严格使用槽位 ID 防止 serverId=1001 端口撞段）
*/
func (nodeConfig NodeConfig) ListenRPCPort() int32 {
	offset := nodeConfig.ID - 1
	switch nodeConfig.Kind {
	case "portal":
		return nodeConfig.PortalBaseRPCPort + offset
	case "game":
		return nodeConfig.GameBaseRPCPort + offset
	case "center":
		return nodeConfig.CenterBaseRPCPort + offset
	case "alliance":
		return nodeConfig.AllianceBaseRPCPort + offset
	case "insight":
		return nodeConfig.InsightBaseRPCPort + offset
	default:
		return 0
	}
}

/*
功能: ListenHTTPPort 计算 Portal/Insight 对外 HTTP 监听端口：basePublicPort + id - 1
*/
func (nodeConfig NodeConfig) ListenHTTPPort() int32 {
	offset := nodeConfig.ID - 1
	switch nodeConfig.Kind {
	case "portal":
		return nodeConfig.PortalBaseHTTPPort + offset
	case "insight":
		return nodeConfig.InsightBaseHTTPPort + offset
	default:
		return 0
	}
}

/*
功能: PublicHTTPPort 计算 etcd 注册的 Portal/Insight 对外暴露端口：basePublicPort + portOffset + id - 1
*/
func (nodeConfig NodeConfig) PublicHTTPPort() int32 {
	listenPort := nodeConfig.ListenHTTPPort()
	if listenPort <= 0 {
		return 0
	}
	return listenPort + nodeConfig.PortOffset
}

/*
功能: ListenWSPort 计算 Game 对外 WebSocket 监听端口：basePublicPort + id - 1
*/
func (nodeConfig NodeConfig) ListenWSPort() int32 {
	if nodeConfig.Kind != "game" {
		return 0
	}
	return nodeConfig.GameBaseWSPort + (nodeConfig.ID - 1)
}

/*
功能: PublicWSPort 计算 etcd 注册的 Game 对外暴露 WS 端口：basePublicPort + portOffset + id - 1
*/
func (nodeConfig NodeConfig) PublicWSPort() int32 {
	if nodeConfig.Kind != "game" {
		return 0
	}
	return nodeConfig.GameBaseWSPort + nodeConfig.PortOffset + (nodeConfig.ID - 1)
}

/*
功能: PublicWSURL 返回对外暴露的 WebSocket 直连 URL
*/
func (nodeConfig NodeConfig) PublicWSURL() string {
	return fmt.Sprintf("ws://%s:%d/ws", nodeConfig.PublicIP, nodeConfig.PublicWSPort())
}
