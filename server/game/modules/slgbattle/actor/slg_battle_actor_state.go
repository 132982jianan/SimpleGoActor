package actor

import "simplegoactor/server/game/modules/slgbattle/model"

/*
单场大地图实时战斗状态（由 SlgBattleActor 主循环独占读写）
*/
type SlgBattleActorState struct {
	BattleID      int64                              //战局唯一 ID
	ServerID      int32                              //游戏服业务服号（1~5 或 1001）
	OriginRX      int32                              //战局归属的大地图 Region X 索引
	OriginRY      int32                              //战局归属的大地图 Region Y 索引
	BattleKind    string                             //战局类型（pve / pvp_field / city_siege / building_siege）
	TargetObjID   int64                              //目标静态地图实体 ID
	CenterX       int32                              //战场中心 X 瓦片坐标
	CenterY       int32                              //战场中心 Y 瓦片坐标
	HalfTickCount int32                              //每 500ms 递增一次，偶数拍触发 1Hz 权威回合结算
	Round         int32                              //战局当前已执行的 1Hz 权威回合数
	Finished      bool                               //战局是否已结束结算
	Units         map[int64]*model.BattleParticipant //战局内全部参战单位实体映射表
	UnitOrder     []int64                            //战局内参战单位确定性结算顺序 ID 列表
}
