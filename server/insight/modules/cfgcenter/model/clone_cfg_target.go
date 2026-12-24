package model

/*
批量克隆配置中的单条来源项标识
*/
type CloneCfgTarget struct {
	Group       string `json:"group"`       //来源配置分组
	DataID      string `json:"dataId"`      //来源配置文件名
	TargetGroup string `json:"targetGroup"` //可选目标分组（为空则沿用来源分组）
}
