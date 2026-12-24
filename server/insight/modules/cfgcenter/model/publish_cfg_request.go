package model

/*
新建或更新发布配置请求体（支持 CAS 乐观锁与已知 Schema 强校验）
*/
type PublishCfgRequest struct {
	Namespace       string   `json:"namespace"`       //目标命名空间 ID
	Group           string   `json:"group"`           //目标配置分组
	DataID          string   `json:"dataId"`          //目标配置文件名（统一以 .yml/.yaml 结尾）
	Format          string   `json:"format"`          //配置格式（默认 yaml）
	Content         string   `json:"content"`         //新配置完整正文
	Description     string   `json:"description"`     //配置用途描述
	Tags            []string `json:"tags"`            //标签列表
	Remark          string   `json:"remark"`          //本次变更说明（写入历史记录与审计日志）
	ExpectedVersion *int64   `json:"expectedVersion"` //CAS 乐观锁期望版本号（nil 表示不校验或新建）
	ExpectedMD5     string   `json:"expectedMd5"`     //可选 CAS 期望当前 etcd 正文 MD5（防外部并发覆盖）
	ValidateSchema  *bool    `json:"validateSchema"`  //是否启用已知 Schema 强校验（默认 true）
}
