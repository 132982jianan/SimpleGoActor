package model

/*
配置中心命名空间展示项（含实时统计的生效配置数与默认模板数）
*/
type CfgNamespaceItem struct {
	ID            string `json:"id"`            //命名空间唯一 ID
	Name          string `json:"name"`          //命名空间展示名称
	Description   string `json:"description"`   //用途说明
	BuiltIn       bool   `json:"builtIn"`       //是否为内置命名空间（禁止删除）
	ConfigCount   int    `json:"configCount"`   //当前命名空间下生效配置数量（不含 *_default 模板）
	TemplateCount int    `json:"templateCount"` //当前命名空间下节点上报的默认模板数量
	CreatedBy     string `json:"createdBy"`     //创建人
	CreatedAt     int64  `json:"createdAt"`     //创建时间戳（毫秒）
	UpdatedAt     int64  `json:"updatedAt"`     //最后更新时间戳（毫秒）
}
