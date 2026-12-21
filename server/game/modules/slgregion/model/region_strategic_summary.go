package model

import "simplegoactor/server/common/proto/clientpb"

/*
单块 Region 战略据点、联盟疆域与交火热点汇总快照（供 SlgWorldCoordActor 聚合王座信息与宏观沙盘）
*/
type RegionStrategicSummary struct {
	Nodes       []*clientpb.SlgStrategicNode  `json:"nodes"`       //本块内关隘、圣坛与王座等战略节点列表
	Territories []*clientpb.SlgMacroTerritory `json:"territories"` //本块内联盟领地旗帜与要塞疆域列表
	Hotspots    []*clientpb.SlgMacroHotspot   `json:"hotspots"`    //本块内战略地标与激烈交火热点列表
}
