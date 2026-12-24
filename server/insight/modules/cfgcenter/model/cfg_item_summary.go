package model

/*
配置中心列表摘要项（经 etcd 生效态与 MongoDB 元数据读时融合后返回）
*/
type CfgItemSummary struct {
	Namespace         string   `json:"namespace"`         //命名空间 ID
	Group             string   `json:"group"`             //配置分组
	DataID            string   `json:"dataId"`            //配置文件名
	Format            string   `json:"format"`            //配置格式（yaml / json / text）
	Description       string   `json:"description"`       //配置用途描述
	Tags              []string `json:"tags"`              //标签列表
	ContentMD5        string   `json:"contentMd5"`        //当前 etcd 生效正文的 MD5
	Version           int64    `json:"version"`           //当前逻辑版本号（未纳管或模板为 0）
	EtcdModRevision   int64    `json:"etcdModRevision"`   //当前 etcd ModRevision
	HotReloadable     bool     `json:"hotReloadable"`     //是否为已知热更新配置
	RequireSuperAdmin bool     `json:"requireSuperAdmin"` //是否仅超管可修改（如 mongo.yml / insight.yml）
	IsDefaultTemplate bool     `json:"isDefaultTemplate"` //是否为节点自动上报的 *_default.yml 模板
	HasActiveConfig   bool     `json:"hasActiveConfig"`   //对默认模板：同组是否已存在对应生效配置
	SyncSource        string   `json:"syncSource"`        //读时融合状态（managed / template / external）
	UpdatedBy         string   `json:"updatedBy"`         //最后修改人
	UpdatedAt         int64    `json:"updatedAt"`         //最后修改时间戳（毫秒）
}
