package model

/*
管理后台白名单查询参数
*/
type WhitelistQuery struct {
	TargetType    string //all / account / ip
	Keyword       string //账号、IP 或备注关键字
	OnlyEffective bool   //是否仅展示当前有效放行记录
	Page          int    //页码
	PageSize      int    //每页条数
}
