package model

import "simplegoactor/server/common/proto/clientpb"

/*
盟友加入联盟集结仲裁成功后的返回结果（含队长集合点主城坐标供大地图发兵）
*/
type RallyJoinResult struct {
	RallyInfo      *clientpb.SlgRallyInfo //更新后的联盟集结详情视图
	LeaderCityX    int32                  //集结队长主城 X 瓦片坐标（驰援部队行军终点）
	LeaderCityY    int32                  //集结队长主城 Y 瓦片坐标（驰援部队行军终点）
	LeaderPlayerID int64                  //集结队长玩家唯一 ID
}
