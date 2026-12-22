package world

/*
联盟集结发车时记录的单名参战成员原始出兵快照（战毕按占比分兵各回各家）
*/
type SlgRallyContributor struct {
	PlayerID     int64           //参战成员玩家唯一 ID
	Nickname     string          //参战成员角色昵称
	TroopID      int64           //成员参战分配的原始部队 ID（用于释放统帅占用与行军队列槽位）
	HomeCityX    int32           //成员主城大地图 X 瓦片坐标
	HomeCityY    int32           //成员主城大地图 Y 瓦片坐标
	HeroIDs      []int32         //成员出征携带的统帅 ID 列表（首位为主将）
	InitialUnits map[int32]int32 //成员投入集结的原始各兵种数量映射表
}
