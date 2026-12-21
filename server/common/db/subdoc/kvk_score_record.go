package subdoc

/*
KvK 榜单单条持久记录
*/
type KvkScoreRecord struct {
	EntityID  int64  `bson:"entity_id" json:"entityId"`   //排行榜条目所属实体唯一 ID（玩家/联盟/区服）
	Name      string `bson:"name" json:"name"`            //实体、角色、联盟或赛季名称
	Tag       string `bson:"tag" json:"tag"`              //联盟简称标签
	SectorID  int32  `bson:"sector_id" json:"sectorId"`   //逻辑区服 ID（常规服 1~5）
	Score     int64  `bson:"score" json:"score"`          //排行榜或赛季积分
	Kills     int64  `bson:"kills" json:"kills"`          //累计击杀敌军战功数
	UpdatedAt int64  `bson:"updated_at" json:"updatedAt"` //记录最近更新时间戳（毫秒）
}
