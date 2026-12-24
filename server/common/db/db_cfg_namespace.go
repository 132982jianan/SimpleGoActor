package db

/*
配置中心命名空间主档文档（位于 simplegoactor_insight.db_cfg_namespace）
*/
type DbCfgNamespace struct {
	ID          string `bson:"_id"` //命名空间唯一标识（如 public / dev / staging / prod）
	Name        string //命名空间展示名称
	Description string //命名空间用途说明
	BuiltIn     bool   //是否为系统内置命名空间（public 为 true，禁止删除）
	CreatedBy   string //创建人用户名
	CreatedAt   int64  //创建时间戳（毫秒）
	UpdatedAt   int64  //最后更新时间戳（毫秒）
}
