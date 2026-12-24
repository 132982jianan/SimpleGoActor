package model

/*
单条配置完整详情视图（含实时 YAML 正文、版本号与内置 Schema 说明）
*/
type CfgItemDetail struct {
	Namespace         string   `json:"namespace"`         //命名空间 ID
	Group             string   `json:"group"`             //配置分组
	DataID            string   `json:"dataId"`            //配置文件名
	Format            string   `json:"format"`            //配置格式（yaml / json / text）
	Content           string   `json:"content"`           //etcd 中当前生效的完整配置正文
	Description       string   `json:"description"`       //配置用途描述
	Tags              []string `json:"tags"`              //标签列表
	ContentMD5        string   `json:"contentMd5"`        //当前生效正文 32 位小写 MD5
	Version           int64    `json:"version"`           //当前逻辑版本号（CAS 乐观锁依据）
	EtcdModRevision   int64    `json:"etcdModRevision"`   //当前 etcd ModRevision
	HotReloadable     bool     `json:"hotReloadable"`     //是否支持 Watch 热更新
	RequireSuperAdmin bool     `json:"requireSuperAdmin"` //是否仅超级管理员可发布/回滚
	IsDefaultTemplate bool     `json:"isDefaultTemplate"` //是否为 *_default.yml 默认模板
	SyncSource        string   `json:"syncSource"`        //读时融合状态（managed / template / external）
	SchemaKnown       bool     `json:"schemaKnown"`       //是否命中内置强类型 Schema 注册表
	SchemaDescription string   `json:"schemaDescription"` //内置 Schema 说明文案
	UpdatedBy         string   `json:"updatedBy"`         //最后修改人
	UpdatedAt         int64    `json:"updatedAt"`         //最后修改时间戳（毫秒）
}
