package subdoc

/*
坐标书签存档结构
*/
type SlgBookmark struct {
	ID       string `bson:"id" json:"id"`              //实体或 Actor 唯一标识
	Label    string `bson:"label" json:"label"`        //事件展示标签或任务描述
	ServerID int32  `bson:"server_id" json:"serverId"` //游戏服业务服号（1~5 或 1001）
	X        int32  `bson:"x" json:"x"`                //大地图瓦片 X 坐标
	Y        int32  `bson:"y" json:"y"`                //大地图瓦片 Y 坐标
	Tag      int32  `bson:"tag" json:"tag"`            //书签分类标签
}
