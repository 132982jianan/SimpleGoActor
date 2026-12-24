package model

/*
跨命名空间批量克隆配置请求体
*/
type CloneCfgRequest struct {
	SourceNamespace string           `json:"sourceNamespace"` //来源命名空间 ID
	TargetNamespace string           `json:"targetNamespace"` //目标命名空间 ID
	Policy          string           `json:"policy"`          //冲突策略（abort / skip / overwrite，默认 skip）
	Items           []CloneCfgTarget `json:"items"`           //待克隆的配置项清单
}
