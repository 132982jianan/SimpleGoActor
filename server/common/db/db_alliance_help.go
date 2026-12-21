package db

/*
联盟帮助队列文档（位于 simplegoactor_alliance.db_alliance_help）
*/
type DbAllianceHelp struct {
	HelpID          string  `bson:"_id" json:"helpId"`                        // playerId:queueId
	AllianceID      int64   `bson:"alliance_id" json:"allianceId"`            //联盟唯一 ID
	PlayerID        int64   `bson:"player_id" json:"playerId"`                //玩家唯一 ID
	Nickname        string  `bson:"nickname" json:"nickname"`                 //玩家角色昵称
	CurrentServerID int32   `bson:"current_server_id" json:"currentServerId"` //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	QueueID         string  `bson:"queue_id" json:"queueId"`                  //内城队列唯一 ID
	QueueType       int32   `bson:"queue_type" json:"queueType"`              //内城队列类型（建筑/科技/练兵/治疗）
	HelpCount       int32   `bson:"help_count" json:"helpCount"`              //队列当前已获得的盟友加速帮助次数
	MaxHelpCount    int32   `bson:"max_help_count" json:"maxHelpCount"`       //队列允许接受联盟加速帮助的最大次数
	HelperIDs       []int64 `bson:"helper_ids" json:"helperIds"`              //已协助加速的盟友玩家 ID 列表
	CreatedAt       int64   `bson:"created_at" json:"createdAt"`              //记录创建时间戳（毫秒）
}
