package subdoc

/*
英雄编队预设存档结构
*/
type SlgFormationPreset struct {
	SlotIndex int32           `bson:"slot_index" json:"slotIndex"` //出征编队预设槽位索引
	Name      string          `bson:"name" json:"name"`            //实体、角色、联盟或赛季名称
	HeroIDs   []int32         `bson:"hero_ids" json:"heroIds"`     //部队或集结携带的统帅 ID 列表（首位为主将）
	Units     map[int32]int32 `bson:"units" json:"units"`          //各兵种配置 ID 到当前兵力数量的映射表
}
