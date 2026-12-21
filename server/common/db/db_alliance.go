package db

/*
独立联盟服主档文档（位于 simplegoactor_alliance.db_alliance）
*/
type DbAlliance struct {
	AllianceID     int64           `bson:"_id" json:"allianceId"`                 //联盟唯一 ID
	SectorID       int32           `bson:"sector_id" json:"sectorId"`             //逻辑区服 ID（常规服 1~5）
	Name           string          `bson:"name" json:"name"`                      //实体、角色、联盟或赛季名称
	Tag            string          `bson:"tag" json:"tag"`                        //联盟简称标签
	LeaderID       int64           `bson:"leader_id" json:"leaderId"`             //盟主玩家 ID
	LeaderName     string          `bson:"leader_name" json:"leaderName"`         //盟主或集结队长角色昵称
	Notice         string          `bson:"notice" json:"notice"`                  //联盟公告文本
	Level          int32           `bson:"level" json:"level"`                    //当前等级
	Power          int64           `bson:"power" json:"power"`                    //综合战力数值
	TerritoryCount int32           `bson:"territory_count" json:"territoryCount"` //联盟当前已占领的领地旗帜与要塞数量
	TechLevels     map[int32]int32 `bson:"tech_levels" json:"techLevels"`         //各科技配置 ID 当前等级映射表
	TechExp        map[int32]int64 `bson:"tech_exp" json:"techExp"`               //各联盟科技当前累计捐献经验映射
	CreatedAt      int64           `bson:"created_at" json:"createdAt"`           //记录创建时间戳（毫秒）
	UpdatedAt      int64           `bson:"updated_at" json:"updatedAt"`           //记录最近更新时间戳（毫秒）
}

/*
联盟成员关系文档（位于 simplegoactor_alliance.db_alliance_member）
*/
type DbAllianceMember struct {
	PlayerID        int64  `bson:"_id" json:"playerId"`                      //玩家唯一 ID
	AllianceID      int64  `bson:"alliance_id" json:"allianceId"`            //联盟唯一 ID
	SectorID        int32  `bson:"sector_id" json:"sectorId"`                //逻辑区服 ID（常规服 1~5）
	Nickname        string `bson:"nickname" json:"nickname"`                 //玩家角色昵称
	Rank            int32  `bson:"rank" json:"rank"`                         // 1..5（5=盟主）
	OfficialType    int32  `bson:"official_type" json:"officialType"`        //联盟官员职位编号（0=普通，1~4=官员）
	Power           int64  `bson:"power" json:"power"`                       //综合战力数值
	DonatePoints    int64  `bson:"donate_points" json:"donatePoints"`        //成员累计联盟科技捐献积分
	CurrentServerID int32  `bson:"current_server_id" json:"currentServerId"` //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	JoinedAt        int64  `bson:"joined_at" json:"joinedAt"`                //加入联盟时间戳（毫秒）
}

/*
入盟申请文档（位于 simplegoactor_alliance.db_alliance_apply）
*/
type DbAllianceApply struct {
	ID         string `bson:"_id" json:"id"`                 // allianceId:playerId
	AllianceID int64  `bson:"alliance_id" json:"allianceId"` //联盟唯一 ID
	PlayerID   int64  `bson:"player_id" json:"playerId"`     //玩家唯一 ID
	Nickname   string `bson:"nickname" json:"nickname"`      //玩家角色昵称
	Power      int64  `bson:"power" json:"power"`            //综合战力数值
	Message    string `bson:"message" json:"message"`        //入盟申请附言或提示消息
	AppliedAt  int64  `bson:"applied_at" json:"appliedAt"`   //提交入盟申请时间戳（毫秒）
}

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
	HelperIDs       []int64 `bson:"helper_ids" json:"helperIds"`              //HelperIDs 字段数据
	CreatedAt       int64   `bson:"created_at" json:"createdAt"`              //记录创建时间戳（毫秒）
}

/*
联盟日志文档（位于 simplegoactor_alliance.db_alliance_log）
*/
type DbAllianceLog struct {
	ID         string `bson:"_id" json:"id"`                 //实体或 Actor 唯一标识
	AllianceID int64  `bson:"alliance_id" json:"allianceId"` //联盟唯一 ID
	Content    string `bson:"content" json:"content"`        //文本正文内容
	CreatedAt  int64  `bson:"created_at" json:"createdAt"`   //记录创建时间戳（毫秒）
}
