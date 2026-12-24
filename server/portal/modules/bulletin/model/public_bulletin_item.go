package model

/*
Portal 对外公开的单条生效公告视图
*/
type PublicBulletinItem struct {
	BulletinID int64   `json:"bulletinId"` //公告唯一 ID
	Type       int32   `json:"type"`       //公告类型（1=登录公告，2=滚屏公告）
	Title      string  `json:"title"`      //公告标题
	Content    string  `json:"content"`    //公告正文
	Weight     int32   `json:"weight"`     //排序权重
	BeginTime  int64   `json:"beginTime"`  //上线时间戳（毫秒）
	EndTime    int64   `json:"endTime"`    //下线时间戳（毫秒）
	Duration   int32   `json:"duration"`   //滚屏播报间隔（分钟）
	Position   []int32 `json:"position"`   //滚屏显示区域（1=跑马灯，2=聊天框）
}
