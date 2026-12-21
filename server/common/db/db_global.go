package db

/*
KvK 榜单单条持久记录
*/
type DbKvkScoreRecord struct {
	EntityID  int64  `bson:"entity_id" json:"entityId"`   //排行榜条目所属实体唯一 ID（玩家/联盟/区服）
	Name      string `bson:"name" json:"name"`            //实体、角色、联盟或赛季名称
	Tag       string `bson:"tag" json:"tag"`              //联盟简称标签
	SectorID  int32  `bson:"sector_id" json:"sectorId"`   //逻辑区服 ID（常规服 1~5）
	Score     int64  `bson:"score" json:"score"`          //排行榜或赛季积分
	Kills     int64  `bson:"kills" json:"kills"`          //累计击杀敌军战功数
	UpdatedAt int64  `bson:"updated_at" json:"updatedAt"` //记录最近更新时间戳（毫秒）
}

/*
KvK 赛季阶段与跨服三榜存档文档（位于 simplegoactor_global.db_kvk_state）
*/
type DbKvkState struct {
	CrossBlockID   int32              `bson:"_id" json:"crossBlockId"`               //CrossBlockID 唯一标识
	SeasonID       int32              `bson:"season_id" json:"seasonId"`             //KvK 赛季唯一编号
	SeasonName     string             `bson:"season_name" json:"seasonName"`         //KvK 赛季展示名称
	Phase          int32              `bson:"phase" json:"phase"`                    //KvK 赛季当前阶段编号（1~5）
	PhaseStartMs   int64              `bson:"phase_start_ms" json:"phaseStartMs"`    //KvK 当前阶段开始时间戳（毫秒）
	PhaseEndMs     int64              `bson:"phase_end_ms" json:"phaseEndMs"`        //KvK 当前阶段结束时间戳（毫秒）
	PlayerScores   []DbKvkScoreRecord `bson:"player_scores" json:"playerScores"`     //KvK 个人积分统计映射表
	AllianceScores []DbKvkScoreRecord `bson:"alliance_scores" json:"allianceScores"` //KvK 联盟积分与排名统计映射表
	SectorScores   []DbKvkScoreRecord `bson:"sector_scores" json:"sectorScores"`     //KvK 各参战区服总积分统计列表
	Settled        bool               `bson:"settled" json:"settled"`                //KvK 赛季奖励是否已结算发奖
	UpdatedAt      int64              `bson:"updated_at" json:"updatedAt"`           //记录最近更新时间戳（毫秒）
}

/*
邮件道具附件
*/
type DbMailAttachment struct {
	ItemID int32 `bson:"item_id" json:"itemId"` //道具配置 ID
	Count  int64 `bson:"count" json:"count"`    //Count 数量统计
}

/*
全局跨服战报与系统邮件文档（位于 simplegoactor_global.db_mail）
*/
type DbMail struct {
	MailID      int64              `bson:"_id" json:"mailId"`              //邮件唯一 ID
	ReceiverID  int64              `bson:"receiver_id" json:"receiverId"`  //邮件收件玩家 ID
	Category    int32              `bson:"category" json:"category"`       //邮件分类（系统/战报/侦查/采集/联盟）
	Title       string             `bson:"title" json:"title"`             //邮件标题
	Content     string             `bson:"content" json:"content"`         //文本正文内容
	ReportJSON  string             `bson:"report_json" json:"reportJson"`  //结构化战报或侦查报告 JSON 文本
	Attachments []DbMailAttachment `bson:"attachments" json:"attachments"` //邮件附带的道具奖励附件列表
	Read        bool               `bson:"read" json:"read"`               //邮件是否已读标记
	Claimed     bool               `bson:"claimed" json:"claimed"`         //邮件附件是否已领取核销
	CreatedAt   int64              `bson:"created_at" json:"createdAt"`    //记录创建时间戳（毫秒）
	ExpireAt    int64              `bson:"expire_at" json:"expireAt"`      //记录或 Token 过期时间戳（毫秒）
}

/*
分布式逻辑时钟全局偏移持久文档（位于 simplegoactor_global.db_global_clock）
*/
type DbGlobalClock struct {
	ID           string `bson:"_id" json:"id"`                     //实体或 Actor 唯一标识
	OffsetMillis int64  `bson:"offset_millis" json:"offsetMillis"` //全局逻辑时钟快进偏移毫秒数
	UpdatedAt    int64  `bson:"updated_at" json:"updatedAt"`       //记录最近更新时间戳（毫秒）
}
