package model

/*
管理后台封禁记录展示条目（含生效状态与解封信息）
*/
type BlockItem struct {
	BlockID      int64  `json:"blockId"`      //封禁记录唯一 ID
	TargetType   string `json:"targetType"`   //目标类型（account / role / ip）
	TargetValue  string `json:"targetValue"`  //目标值（账号名 / 玩家 ID / IP）
	Account      string `json:"account"`      //关联账号名
	PlayerID     int64  `json:"playerId"`     //关联玩家 ID
	Nickname     string `json:"nickname"`     //关联角色昵称
	ServerID     int32  `json:"serverId"`     //所属区服（0=全服）
	BlockType    string `json:"blockType"`    //封禁类型（login / chat）
	StartTime    int64  `json:"startTime"`    //生效时间戳（毫秒）
	EndTime      int64  `json:"endTime"`      //截止时间戳（毫秒，0=永久）
	Permanent    bool   `json:"permanent"`    //是否永久封禁
	Active       bool   `json:"active"`       //当前是否生效中
	Reason       string `json:"reason"`       //封禁原因
	Operator     string `json:"operator"`     //封禁操作人
	Removed      bool   `json:"removed"`      //是否已解封/被覆盖
	RemovedBy    string `json:"removedBy"`    //解封操作人
	RemovedAt    int64  `json:"removedAt"`    //解封时间戳（毫秒）
	RemoveReason string `json:"removeReason"` //解封或覆盖原因
	CreatedAt    int64  `json:"createdAt"`    //创建时间戳（毫秒）
}
