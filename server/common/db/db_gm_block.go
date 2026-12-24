package db

/*
GM 封禁与禁言记录文档（位于 simplegoactor_global.db_gm_block，Insight 写入、Portal 与 Game 登录/聊天实时校验）
*/
type DbGmBlock struct {
	BlockID      int64  `bson:"_id"` //封禁记录唯一 ID
	TargetType   string //封禁目标类型（account / role / ip）
	TargetValue  string //标准化封禁目标值（账号名 / 玩家 ID 字符串 / IP 地址）
	Account      string //关联账号名（角色封禁时自动回填，便于检索与实时踢下线）
	PlayerID     int64  //角色封禁时的玩家 ID
	Nickname     string //角色封禁时回填的玩家昵称
	ServerID     int32  //角色所属区服 ID（账号/IP 全服封禁时为 0）
	BlockType    string //封禁动作类型（login=封号禁登，chat=禁言）
	StartTime    int64  //封禁生效时间戳（毫秒）
	EndTime      int64  //封禁截止时间戳（毫秒，0 表示永久封禁）
	Permanent    bool   //是否永久封禁
	Reason       string //封禁原因说明
	Operator     string //执行封禁的 GM 账号
	Removed      bool   //是否已解封或被新封禁记录覆盖
	RemovedBy    string //执行解封或覆盖的 GM 账号
	RemovedAt    int64  //解封或覆盖时间戳（毫秒）
	RemoveReason string //解封或覆盖原因说明
	CreatedAt    int64  //记录创建时间戳（毫秒）
}
