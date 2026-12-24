package model

/*
etcd 节点浏览响应（同时支持目录树与平铺列表视图）
*/
type EtcdTreeResponse struct {
	Endpoint string          `json:"endpoint"` //本次查询使用的 etcd 端点
	Prefix   string          `json:"prefix"`   //本次查询的前缀
	Mode     string          `json:"mode"`     //浏览模式（tree / list）
	Total    int             `json:"total"`    //匹配到的叶子 Key 总数
	Tree     []*EtcdTreeNode `json:"tree"`     //目录树结构（mode=tree 时返回）
	Items    []EtcdNodeItem  `json:"items"`    //平铺列表（mode=list 或供快速检索使用）
}
