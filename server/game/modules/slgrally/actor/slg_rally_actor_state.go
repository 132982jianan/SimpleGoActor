package actor

import "simplegoactor/server/game/modules/slgrally/model"

/*
单个集结的内存完整状态
*/
type SlgRallyActorState struct {
	RallyID        int64                        //联盟集结房间唯一 ID
	ServerID       int32                        //游戏服业务服号（1~5 或 1001）
	AllianceID     int64                        //联盟唯一 ID
	AllianceTag    string                       //联盟简称标签（如 KNT）
	HomeSectorID   int32                        //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeaderPlayerID int64                        //集结发起队长玩家 ID
	LeaderName     string                       //集结队长角色昵称
	LeaderCityX    int32                        //集结队长主城 X 瓦片坐标
	LeaderCityY    int32                        //集结队长主城 Y 瓦片坐标
	TargetObjID    int64                        //目标静态地图实体 ID
	TargetTroopID  int64                        //目标敌方行军部队 ID
	TargetName     string                       //集结目标展示名称
	TargetX        int32                        //目标大地图 X 瓦片坐标
	TargetY        int32                        //目标大地图 Y 瓦片坐标
	State          int32                        //集结状态（1=集结等待 2=已发车行军 3=交战 4=已结束）
	LaunchTimeMs   int64                        //联盟集结倒计时到期发车时间戳（毫秒）
	MaxTroops      int32                        //集结最大总兵力容量上限
	Members        map[int64]*model.RallyMember //集结参与成员映射表（玩家 ID -> 成员出兵详情）
	MemberOrder    []int64                      //集结成员加入先后顺序的玩家 ID 列表
}
