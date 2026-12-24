package model

/*
管理后台公告查询筛选参数
*/
type BulletinQuery struct {
	Type     int32  //公告类型过滤（0=全部，1=登录公告，2=滚屏公告）
	Status   string //实时状态过滤（all / pending / active / offline）
	Keyword  string //标题或正文关键字
	Page     int    //页码（从 1 开始）
	PageSize int    //每页条数
}
