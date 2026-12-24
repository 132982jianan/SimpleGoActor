package model

/*
一键回滚配置至指定历史版本请求体
*/
type RollbackCfgRequest struct {
	HistoryID int64  `json:"historyId"` //目标历史快照记录 ID
	Remark    string `json:"remark"`    //回滚说明备注
}
