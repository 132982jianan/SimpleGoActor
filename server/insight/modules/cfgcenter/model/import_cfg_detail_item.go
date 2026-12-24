package model

/*
批量导入或克隆单条配置处理结果明细
*/
type ImportCfgDetailItem struct {
	Group   string `json:"group"`   //目标分组
	DataID  string `json:"dataId"`  //目标配置文件名
	Status  string `json:"status"`  //处理结果（imported / skipped / failed）
	Message string `json:"message"` //详情说明或失败原因
}
