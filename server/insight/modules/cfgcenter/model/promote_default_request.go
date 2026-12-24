package model

/*
基于节点自动上报的 *_default.yml 默认模板一键创建/启用生效配置请求体
*/
type PromoteDefaultRequest struct {
	Namespace      string   `json:"namespace"`      //目标命名空间 ID
	Group          string   `json:"group"`          //模板所在分组（通常为 DEFAULT_GROUP）
	TemplateDataID string   `json:"templateDataId"` //模板文件名（如 log_default.yml）
	TargetGroup    string   `json:"targetGroup"`    //可选目标生效分组（为空则与模板同组）
	Content        string   `json:"content"`        //可选自定义正文（为空则直接沿用模板内容）
	Description    string   `json:"description"`    //配置描述
	Tags           []string `json:"tags"`           //标签数组
	Remark         string   `json:"remark"`         //变更备注
}
