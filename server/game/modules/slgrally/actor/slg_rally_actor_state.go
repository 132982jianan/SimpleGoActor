package actor

import "simplegoactor/server/common/db/subdoc"

/*
集结单个参与成员
*/
type RallyMember struct {
	PlayerID     int64                      //玩家唯一 ID
	Nickname     string                     //玩家角色昵称
	HeroIDs      []int32                    //部队或集结携带的统帅 ID 列表（首位为主将）
	Units        map[int32]int32            //各兵种配置 ID 到当前兵力数量的映射表
	TroopCount   int32                      //集结成员投入的总兵力数
	HomeCityX    int32                      //所属主城在大地图的 X 瓦片坐标
	HomeCityY    int32                      //所属主城在大地图的 Y 瓦片坐标
	Arrived      bool                       //集结成员部队是否已抵达队长主城集合
	AttrSnapshot subdoc.SlgBattleAttrSnapshot //出征时刻固化的部队战斗属性快照
}

/*
单个集结的内存完整状态
*/
type SlgRallyActorState struct {
	RallyID        int64                  //联盟集结房间唯一 ID
	ServerID       int32                  //游戏服业务服号（1~5 或 1001）
	AllianceID     int64                  //联盟唯一 ID
	AllianceTag    string                 //联盟简称标签（如 KNT）
	HomeSectorID   int32                  //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeaderPlayerID int64                  //集结发起队长玩家 ID
	LeaderName     string                 //盟主或集结队长角色昵称
	LeaderCityX    int32                  //集结队长主城 X 瓦片坐标
	LeaderCityY    int32                  //集结队长主城 Y 瓦片坐标
	TargetObjID    int64                  //目标静态地图实体 ID
	TargetTroopID  int64                  //目标敌方行军部队 ID
	TargetName     string                 //集结或行军目标展示名称
	TargetX        int32                  //目标大地图 X 瓦片坐标
	TargetY        int32                  //目标大地图 Y 瓦片坐标
	State          int32                  // 1=集结等待 2=已发车行军 3=交战 4=已结束
	LaunchTimeMs   int64                  //联盟集结倒计时到期发车时间戳（毫秒）
	MaxTroops      int32                  //最大兵力容量或开战初始兵力
	Members        map[int64]*RallyMember //集结参与成员映射表（玩家 ID -> 成员出兵详情）
	MemberOrder    []int64                //集结成员加入先后顺序的玩家 ID 列表
}
