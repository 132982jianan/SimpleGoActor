package db

/*
GM 公告配置文档（位于 simplegoactor_global.db_gm_bulletin，Insight 管理写入、Portal 读取下发）
*/
type DbGmBulletin struct {
	BulletinID   int64   `bson:"_id"` //公告唯一 ID
	Type         int32   //公告类型（1=登录公告，2=滚屏公告）
	Title        string  //公告标题（登录公告必填）
	Content      string  //公告正文内容
	Weight       int32   //排序权重（越大越靠前）
	SectorIDs    []int32 //生效目标区服 ID 列表（空表示全服生效）
	BeginTime    int64   //上线生效时间戳（毫秒）
	EndTime      int64   //下线截止时间戳（毫秒）
	Duration     int32   //滚屏公告播报间隔（分钟，仅滚屏公告有效）
	Position     []int32 //滚屏公告显示位置（1=跑马灯，2=聊天框）
	Offline      bool    //是否被 GM 手动提前下线
	LastOperator string  //最后一次编辑或下线操作人
	CreatedAt    int64   //创建时间戳（毫秒）
	UpdatedAt    int64   //最近更新时间戳（毫秒）
}
