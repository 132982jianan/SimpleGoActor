package model

/*
配置 YAML 语法与已知 Schema 预校验请求体
*/
type ValidateCfgRequest struct {
	DataID         string `json:"dataId"`         //目标配置文件名（如 log.yml）
	Content        string `json:"content"`        //待校验的 YAML 正文
	ValidateSchema bool   `json:"validateSchema"` //是否启用已知 Schema 强校验（KnownFields + Validate）
}
