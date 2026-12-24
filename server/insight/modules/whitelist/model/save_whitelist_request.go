package model

/*
新增或更新白名单的请求载荷
*/
type SaveWhitelistRequest struct {
	TargetType  string `json:"targetType"`  //白名单维度（account / ip，更新时可留空）
	TargetValue string `json:"targetValue"` //目标账号名或 IP 地址（更新时可留空）
	Remark      string `json:"remark"`      //用途备注
	Enabled     *bool  `json:"enabled"`     //是否启用（新增默认 true）
	ExpireAt    int64  `json:"expireAt"`    //过期时间戳（毫秒，0 表示永久有效）
}
