package model

/*
etcd 目录树模式层级节点（按分隔符 "/" 组装）
*/
type EtcdTreeNode struct {
	Key            string          `json:"key"`            //当前节点对应的完整路径
	Label          string          `json:"label"`          //树形面板中展示的短名称
	IsDir          bool            `json:"isDir"`          //是否为虚拟目录节点
	HasValue       bool            `json:"hasValue"`       //当前路径自身是否也存在实际 KV 值
	CreateRevision int64           `json:"createRevision"` //创建版本号
	ModRevision    int64           `json:"modRevision"`    //修改版本号
	Lease          int64           `json:"lease"`          //租约 ID
	Children       []*EtcdTreeNode `json:"children"`       //子节点列表
}
