package manager

import (
	"testing"

	"simplegoactor/server/insight/modules/etcdadmin/model"
)

/*
功能: TestBuildEtcdTree 验证扁平 etcd KV 路径组装为有序层级目录树
*/
func TestBuildEtcdTree(t *testing.T) {
	items := []model.EtcdNodeItem{
		{Key: "/simplegoactor/nodes/portal/1", ModRevision: 10},
		{Key: "/simplegoactor/nodes/game/1", ModRevision: 11},
		{Key: "/simplegoactor/nodes/game/1001", ModRevision: 12},
		{Key: "/simplegoactor/routing/alliance_replace", ModRevision: 13},
	}

	tree := BuildEtcdTree(items)
	if len(tree) != 1 || tree[0].Key != "/" || len(tree[0].Children) != 1 {
		t.Fatalf("unexpected root tree: %+v", tree)
	}
	appDir := tree[0].Children[0]
	if appDir.Key != "/simplegoactor" || len(appDir.Children) != 2 {
		t.Fatalf("unexpected /simplegoactor children: %+v", appDir.Children)
	}
	if appDir.Children[0].Label != "nodes" || appDir.Children[1].Label != "routing" {
		t.Fatalf("expected sorted dirs [nodes, routing], got [%s, %s]", appDir.Children[0].Label, appDir.Children[1].Label)
	}
}
