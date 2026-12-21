package subdoc

/*
持久化寻路折点
*/
type SlgTilePos struct {
	X int32 `bson:"x" json:"x"` //大地图瓦片 X 坐标
	Y int32 `bson:"y" json:"y"` //大地图瓦片 Y 坐标
}
