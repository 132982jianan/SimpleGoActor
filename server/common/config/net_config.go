package config

import "fmt"

const DataIDNet = "net.yml" //集群网络端口基准与联盟分片配置文件名

/*
全集群各节点端口基准、统一偏移量与联盟服固定分片槽位配置（冷加载，修改需重启生效）
*/
type NetConfig struct {
	PortOffset          int32 `yaml:"port_offset"`            //宿主机统一端口偏移量（默认 0，Docker 环境由环境变量覆盖为 10000）
	PortalBaseHTTPPort  int32 `yaml:"portal_base_http_port"`  //Portal 入口服基础 HTTP 监听端口
	PortalBaseRPCPort   int32 `yaml:"portal_base_rpc_port"`   //Portal 入口服基础 RPC 监听端口
	GameBaseWSPort      int32 `yaml:"game_base_ws_port"`      //Game 节点基础 WebSocket 对外端口
	GameBaseRPCPort     int32 `yaml:"game_base_rpc_port"`     //Game 节点基础 RPC 监听端口
	CenterBaseRPCPort   int32 `yaml:"center_base_rpc_port"`   //Center 跨服协调服基础 RPC 监听端口
	AllianceBaseRPCPort int32 `yaml:"alliance_base_rpc_port"` //独立联盟服基础 RPC 监听端口
	AllianceShardCount  int32 `yaml:"alliance_shard_count"`   //联盟服固定分片槽位数（必须为 2^n，对齐 LF modCount，默认 4）
	InsightBaseHTTPPort int32 `yaml:"insight_base_http_port"` //Insight 运维后台基础 HTTP 监听端口
	InsightBaseRPCPort  int32 `yaml:"insight_base_rpc_port"`  //Insight 运维后台基础 RPC 监听端口
}

/*
功能: DataID 返回对应的配置中心 DataID 文件名
*/
func (netConfig NetConfig) DataID() string {
	return DataIDNet
}

/*
功能: ApplyDefaults 在反序列化前填充默认端口基准与联盟分片配置
*/
func (netConfig *NetConfig) ApplyDefaults() {
	netConfig.PortOffset = 0
	netConfig.PortalBaseHTTPPort = 20000
	netConfig.PortalBaseRPCPort = 21000
	netConfig.GameBaseWSPort = 20100
	netConfig.GameBaseRPCPort = 21200
	netConfig.CenterBaseRPCPort = 21300
	netConfig.AllianceBaseRPCPort = 21400
	netConfig.AllianceShardCount = 4
	netConfig.InsightBaseHTTPPort = 20500
	netConfig.InsightBaseRPCPort = 21500
}

/*
功能: Validate 校验网络端口基准与联盟分片槽位数（必须为 2 的正整数次幂）
*/
func (netConfig NetConfig) Validate() error {
	if netConfig.PortOffset < 0 || netConfig.PortOffset > 50000 {
		return fmt.Errorf("net.yml: port_offset 必须在 0~50000 之间，当前值=%d", netConfig.PortOffset)
	}
	if err := validateBasePort("portal_base_http_port", netConfig.PortalBaseHTTPPort); err != nil {
		return err
	}
	if err := validateBasePort("portal_base_rpc_port", netConfig.PortalBaseRPCPort); err != nil {
		return err
	}
	if err := validateBasePort("game_base_ws_port", netConfig.GameBaseWSPort); err != nil {
		return err
	}
	if err := validateBasePort("game_base_rpc_port", netConfig.GameBaseRPCPort); err != nil {
		return err
	}
	if err := validateBasePort("center_base_rpc_port", netConfig.CenterBaseRPCPort); err != nil {
		return err
	}
	if err := validateBasePort("alliance_base_rpc_port", netConfig.AllianceBaseRPCPort); err != nil {
		return err
	}
	if err := validateBasePort("insight_base_http_port", netConfig.InsightBaseHTTPPort); err != nil {
		return err
	}
	if err := validateBasePort("insight_base_rpc_port", netConfig.InsightBaseRPCPort); err != nil {
		return err
	}
	if !isPowerOfTwoInt32(netConfig.AllianceShardCount) {
		return fmt.Errorf("net.yml: alliance_shard_count 必须为 2 的正整数次幂（如 1/2/4/8），当前值=%d", netConfig.AllianceShardCount)
	}
	return nil
}

/*
功能: validateBasePort 校验单个监听基础端口处于 1~65535 合法区间
*/
func validateBasePort(fieldName string, port int32) error {
	if port <= 0 || port > 65535 {
		return fmt.Errorf("net.yml: %s 必须在 1~65535 之间，当前值=%d", fieldName, port)
	}
	return nil
}
