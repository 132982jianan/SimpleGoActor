package model

import worldsub "simplegoactor/server/common/db/subdoc/world"

/*
集结单个参与成员
*/
type RallyMember struct {
	PlayerID     int64                          //玩家唯一 ID
	Nickname     string                         //玩家角色昵称
	HeroIDs      []int32                        //成员携带的统帅 ID 列表（首位为主将）
	Units        map[int32]int32                //各兵种配置 ID 到出兵数量的映射表
	TroopCount   int32                          //集结成员投入的总兵力数
	HomeCityX    int32                          //所属主城在大地图的 X 瓦片坐标
	HomeCityY    int32                          //所属主城在大地图的 Y 瓦片坐标
	Arrived      bool                           //集结成员部队是否已抵达队长主城集合
	AttrSnapshot worldsub.SlgBattleAttrSnapshot //出征时刻固化的部队战斗属性快照
}
