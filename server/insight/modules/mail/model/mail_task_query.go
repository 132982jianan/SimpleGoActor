package model

/*
管理后台邮件调度任务查询参数
*/
type MailTaskQuery struct {
	Status   string //all / pending / sending / sent / failed / deleted
	Keyword  string //标题、正文、原因或操作人关键字
	Page     int    //页码
	PageSize int    //每页条数
}
