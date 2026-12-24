package config

import "fmt"

const DataIDDebug = "debug.yml" //GM 调试与协议日志热更配置文件名

/*
GM 调试、命令与协议详细日志热更配置（对标参考版 debug.yml，支持 Watch 秒级热更新）
*/
type DebugConfig struct {
	GmAPIEnable             bool `yaml:"gm_api_enable"`              //Portal 本地 /api/gm/* 调试接口开关
	GmCmdEnable             bool `yaml:"gm_cmd_enable"`              //玩家聊天/GM 命令开关
	ProtocolDetailLogEnable bool `yaml:"protocol_detail_log_enable"` //是否打印协议明文调试日志
	ProtocolDetailLogSize   int  `yaml:"protocol_detail_log_size"`   //协议日志截断字节上限
	BattleDebugLogEnable    bool `yaml:"battle_debug_log_enable"`    //SLG 团战详细回合日志开关
}

/*
功能: DataID 返回对应的配置中心 DataID 文件名
*/
func (debugConfig DebugConfig) DataID() string {
	return DataIDDebug
}

/*
功能: ApplyDefaults 在反序列化前填充调试配置默认值
*/
func (debugConfig *DebugConfig) ApplyDefaults() {
	debugConfig.GmAPIEnable = true
	debugConfig.GmCmdEnable = true
	debugConfig.ProtocolDetailLogEnable = false
	debugConfig.ProtocolDetailLogSize = 1024
	debugConfig.BattleDebugLogEnable = false
}

/*
功能: Validate 校验调试配置合法性
*/
func (debugConfig DebugConfig) Validate() error {
	if debugConfig.ProtocolDetailLogSize < 0 || debugConfig.ProtocolDetailLogSize > 65536 {
		return fmt.Errorf("debug.yml: protocol_detail_log_size 必须在 0~65536 之间，当前值=%d", debugConfig.ProtocolDetailLogSize)
	}
	return nil
}
