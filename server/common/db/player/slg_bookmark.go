package player

/*
坐标书签存档结构
*/
type SlgBookmark struct {
	ID       string //书签唯一标识
	Label    string //书签展示名称
	ServerID int32  //游戏服业务服号（1~5 或 1001）
	X        int32  //大地图瓦片 X 坐标
	Y        int32  //大地图瓦片 Y 坐标
	Tag      int32  //书签分类标签
}
