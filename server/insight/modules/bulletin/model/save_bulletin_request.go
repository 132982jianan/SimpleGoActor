package model

/*
发布或编辑公告的请求载荷
*/
type SaveBulletinRequest struct {
	Type      int32   `json:"type"`      //公告类型（1=登录公告，2=滚屏公告）
	Title     string  `json:"title"`     //公告标题（登录公告必填）
	Content   string  `json:"content"`   //公告正文内容
	Weight    int32   `json:"weight"`    //排序权重
	SectorIDs []int32 `json:"sectorIds"` //目标区服列表（空表示全服）
	BeginTime int64   `json:"beginTime"` //上线时间戳（毫秒）
	EndTime   int64   `json:"endTime"`   //下线时间戳（毫秒）
	Duration  int32   `json:"duration"`  //滚屏播报间隔（分钟，滚屏公告必填）
	Position  []int32 `json:"position"`  //滚屏显示位置（1=跑马灯，2=聊天框）
}
