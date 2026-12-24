package model

/*
管理后台白名单条目视图（含实时有效状态与账号角色摘要）
*/
type WhitelistItem struct {
	WhitelistID int64                `json:"whitelistId"` //白名单记录唯一 ID
	TargetType  string               `json:"targetType"`  //白名单维度（account / ip）
	TargetValue string               `json:"targetValue"` //目标账号名或 IP 地址
	Remark      string               `json:"remark"`      //备注说明
	Enabled     bool                 `json:"enabled"`     //是否启用
	Effective   bool                 `json:"effective"`   //当前逻辑时间是否处于生效放行状态
	ExpireAt    int64                `json:"expireAt"`    //过期时间戳（毫秒，0=永久有效）
	Operator    string               `json:"operator"`    //最后操作人
	Roles       []WhitelistRoleBrief `json:"roles"`       //账号名下的角色摘要列表
	CreatedAt   int64                `json:"createdAt"`   //创建时间戳（毫秒）
	UpdatedAt   int64                `json:"updatedAt"`   //更新时间戳（毫秒）
}
