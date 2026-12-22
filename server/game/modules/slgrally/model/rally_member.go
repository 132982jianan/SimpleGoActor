package model

import "simplegoactor/server/common/db/world"

/*
集结单个参与成员
*/
type RallyMember struct {
	PlayerID     int64                       //玩家唯一 ID
	Nickname     string                      //玩家角色昵称
	TroopID      int64                       //成员集结出征或驰援行军对应的大地图部队 ID（用于召回与释放统帅槽位）
	HeroIDs      []int32                     //成员携带的统帅 ID 列表（首位为主将）
	Units        map[int32]int32             //各兵种配置 ID 到出兵数量的映射表
	TroopCount   int32                       //集结成员投入的总兵力数
	HomeCityX    int32                       //所属主城在大地图的 X 瓦片坐标
	HomeCityY    int32                       //所属主城在大地图的 Y 瓦片坐标
	Arrived      bool                        //集结成员部队是否已抵达队长主城集合
	ArriveTimeMs int64                       //未抵达时的预计汇合时间戳（毫秒）
	AttrSnapshot world.SlgBattleAttrSnapshot //出征时刻固化的部队战斗属性快照
}
