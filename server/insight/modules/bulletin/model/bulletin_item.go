package model

/*
管理后台公告列表展示条目（含实时计算的待生效/生效中/已下线状态）
*/
type BulletinItem struct {
	BulletinID   int64   `json:"bulletinId"`   //公告唯一 ID
	Type         int32   `json:"type"`         //公告类型（1=登录公告，2=滚屏公告）
	Title        string  `json:"title"`        //公告标题
	Content      string  `json:"content"`      //公告正文内容
	Weight       int32   `json:"weight"`       //排序权重
	SectorIDs    []int32 `json:"sectorIds"`    //目标区服列表（空表示全服）
	BeginTime    int64   `json:"beginTime"`    //上线时间戳（毫秒）
	EndTime      int64   `json:"endTime"`      //下线时间戳（毫秒）
	Duration     int32   `json:"duration"`     //滚屏播报间隔（分钟）
	Position     []int32 `json:"position"`     //滚屏显示位置（1=跑马灯，2=聊天框）
	Offline      bool    `json:"offline"`      //是否已手动提前下线
	Status       string  `json:"status"`       //实时计算状态（pending / active / offline）
	LastOperator string  `json:"lastOperator"` //最后操作人
	CreatedAt    int64   `json:"createdAt"`    //创建时间戳（毫秒）
	UpdatedAt    int64   `json:"updatedAt"`    //更新时间戳（毫秒）
}
