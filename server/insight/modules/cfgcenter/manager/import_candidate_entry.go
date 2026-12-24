package manager

/*
待批量导入或跨命名空间克隆的单条配置内部条目
*/
type importCandidateEntry struct {
	group   string //目标分组
	dataID  string //目标配置文件名
	content string //配置原文
}
