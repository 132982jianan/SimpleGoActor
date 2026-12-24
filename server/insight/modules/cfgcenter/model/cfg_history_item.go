package model

/*
配置变更历史单条记录视图（含变更前后全文便于并排 Diff）
*/
type CfgHistoryItem struct {
	ID              int64  `json:"id"`              //历史记录全局唯一 ID
	Namespace       string `json:"namespace"`       //命名空间 ID
	Group           string `json:"group"`           //配置分组
	DataID          string `json:"dataId"`          //配置文件名
	Version         int64  `json:"version"`         //变更后版本号
	OpType          string `json:"opType"`          //操作类型（CREATE/UPDATE/ROLLBACK/DELETE/IMPORT/PROMOTE_DEFAULT）
	Content         string `json:"content"`         //变更后正文（DELETE 时为删前正文）
	PrevContent     string `json:"prevContent"`     //变更前正文
	ContentMD5      string `json:"contentMd5"`      //正文 MD5
	EtcdModRevision int64  `json:"etcdModRevision"` //对应 etcd ModRevision
	Remark          string `json:"remark"`          //变更备注
	Operator        string `json:"operator"`        //操作人用户名
	RemoteIP        string `json:"remoteIp"`        //来源 IP
	CreatedAt       int64  `json:"createdAt"`       //变更时间戳（毫秒）
}
