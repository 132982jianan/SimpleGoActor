package model

/*
新增封禁或禁言请求载荷
*/
type CreateBlockRequest struct {
	TargetType     string `json:"targetType"`     //目标类型（account / role / ip）
	TargetValue    string `json:"targetValue"`    //目标值（账号名 / 玩家 ID / IP）
	BlockType      string `json:"blockType"`      //封禁类型（login / chat）
	DurationMinute int64  `json:"durationMinute"` //封禁时长（分钟，<=0 表示永久封禁）
	Reason         string `json:"reason"`         //封禁原因
}
