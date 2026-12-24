package db

/*
配置中心配置项元数据文档（位于 simplegoactor_insight.db_cfg_item，生效态 YAML 以 etcd 为唯一事实源）
*/
type DbCfgItem struct {
	ID              string   `bson:"_id"` //组合主键 "{namespace}::{group}::{dataId}"
	Namespace       string   //所属命名空间 ID
	Group           string   //配置分组（默认 DEFAULT_GROUP 或单服覆写分组如 game-1001）
	DataID          string   //配置文件名（统一以 .yml/.yaml 结尾）
	Format          string   //配置格式（yaml / json / text）
	Description     string   //配置用途描述
	Tags            []string //业务分类标签数组
	ContentMD5      string   //最近一次经 Insight 发布的正文 MD5（用于读时融合检测外部变更）
	Version         int64    //逻辑递增版本号（每次发布/回滚自增，兼作 CAS 乐观锁版本）
	EtcdModRevision int64    //对应 etcd 写入后的 ModRevision
	HotReloadable   bool     //是否属于已知动态热更新配置
	UpdatedBy       string   //最后修改人用户名
	UpdatedAt       int64    //最后修改时间戳（毫秒）
	CreatedAt       int64    //首次纳管创建时间戳（毫秒）
}
