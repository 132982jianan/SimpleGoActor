package model

/*
配置 YAML 语法与已知 Schema 预校验响应体
*/
type ValidateCfgResponse struct {
	Valid             bool   `json:"valid"`             //校验是否通过
	SchemaKnown       bool   `json:"schemaKnown"`       //是否命中内置 Schema 注册表
	HotReloadable     bool   `json:"hotReloadable"`     //是否支持 Watch 热更新
	RequireSuperAdmin bool   `json:"requireSuperAdmin"` //是否仅超管可修改
	SchemaDescription string `json:"schemaDescription"` //内置 Schema 说明
	ErrorMessage      string `json:"errorMessage"`      //校验失败时的精准错误提示（通过时为空）
}
