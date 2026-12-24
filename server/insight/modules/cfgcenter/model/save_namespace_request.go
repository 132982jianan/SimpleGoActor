package model

/*
新建或更新配置中心命名空间请求体
*/
type SaveNamespaceRequest struct {
	ID          string `json:"id"`          //命名空间唯一 ID（创建时必填：小写字母/数字/短横线）
	Name        string `json:"name"`        //命名空间展示名称
	Description string `json:"description"` //用途说明
}
