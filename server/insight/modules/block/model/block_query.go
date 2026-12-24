package model

/*
管理后台封禁查询参数
*/
type BlockQuery struct {
	TargetType string //all / role / account / ip
	BlockType  string //all / login / chat
	Keyword    string //目标值、账号、昵称或原因关键字
	OnlyActive bool   //true=仅生效中封禁，false=全量封禁历史日志
	Page       int    //页码
	PageSize   int    //每页条数
}
