package manager

import (
	"sort"
	"strings"

	"simplegoactor/server/insight/modules/etcdadmin/model"
)

/*
功能: BuildEtcdTree 将 etcd v3 扁平 KV 列表按 "/" 分隔符组装为有序层级目录树
*/
func BuildEtcdTree(items []model.EtcdNodeItem) []*model.EtcdTreeNode {
	// 1. 构建虚拟根节点与路径索引表
	rootNode := &model.EtcdTreeNode{
		Key:      "/",
		Label:    "/",
		IsDir:    true,
		Children: make([]*model.EtcdTreeNode, 0),
	}
	path2Node := map[string]*model.EtcdTreeNode{
		"/": rootNode,
	}

	// 2. 逐条拆分 Key 路径，自动补齐中间虚拟目录并挂载叶子节点属性
	for _, item := range items {
		fullKey := item.Key
		if fullKey == "" || fullKey == "/" {
			rootNode.HasValue = true
			rootNode.CreateRevision = item.CreateRevision
			rootNode.ModRevision = item.ModRevision
			rootNode.Lease = item.Lease
			continue
		}
		trimmed := strings.TrimPrefix(fullKey, "/")
		segments := strings.Split(trimmed, "/")
		parentNode := rootNode
		currentPath := ""
		for index, segment := range segments {
			if segment == "" {
				continue
			}
			currentPath = currentPath + "/" + segment
			isLeaf := index == len(segments)-1
			existingNode, exists := path2Node[currentPath]
			if !exists {
				existingNode = &model.EtcdTreeNode{
					Key:      currentPath,
					Label:    segment,
					IsDir:    !isLeaf,
					Children: make([]*model.EtcdTreeNode, 0),
				}
				path2Node[currentPath] = existingNode
				parentNode.Children = append(parentNode.Children, existingNode)
				parentNode.IsDir = true
			}
			if isLeaf {
				existingNode.HasValue = true
				existingNode.CreateRevision = item.CreateRevision
				existingNode.ModRevision = item.ModRevision
				existingNode.Lease = item.Lease
			} else {
				existingNode.IsDir = true
			}
			parentNode = existingNode
		}
	}

	// 3. 对整棵树递归排序（目录优先于叶子，同级按路径字典序升序）
	sortTreeChildren(rootNode)
	return []*model.EtcdTreeNode{rootNode}
}

/*
功能: sortTreeChildren 递归对目录树子节点排序（目录优先，再按标签字典序升序）
*/
func sortTreeChildren(parentNode *model.EtcdTreeNode) {
	if len(parentNode.Children) == 0 {
		return
	}
	sort.Slice(parentNode.Children, func(leftIndex int, rightIndex int) bool {
		leftNode := parentNode.Children[leftIndex]
		rightNode := parentNode.Children[rightIndex]
		if leftNode.IsDir != rightNode.IsDir {
			return leftNode.IsDir
		}
		return leftNode.Label < rightNode.Label
	})
	for _, childNode := range parentNode.Children {
		sortTreeChildren(childNode)
	}
}
