package model

/*
批量导入或跨命名空间克隆汇总报告
*/
type ImportCfgResult struct {
	Policy   string                `json:"policy"`   //执行的冲突策略（abort / skip / overwrite）
	Total    int                   `json:"total"`    //待处理配置总数
	Imported int                   `json:"imported"` //成功写入/覆盖条数
	Skipped  int                   `json:"skipped"`  //按策略跳过条数
	Failed   int                   `json:"failed"`   //失败条数
	Details  []ImportCfgDetailItem `json:"details"`  //逐条执行明细
}
