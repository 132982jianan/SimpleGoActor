package model

/*
删除配置项请求体（支持 Query 或 JSON Body 传参，删前自动写入 DELETE 历史快照以支持误删恢复）
*/
type DeleteCfgRequest struct {
	Namespace string `json:"namespace"` //目标命名空间 ID
	Group     string `json:"group"`     //目标配置分组
	DataID    string `json:"dataId"`    //目标配置文件名
	Remark    string `json:"remark"`    //删除说明
}
