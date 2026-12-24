package model

/*
GM 后台账号脱敏展示视图（不含密码哈希）
*/
type GmUserView struct {
	Username           string `json:"username"`           //GM 登录用户名
	Role               string `json:"role"`               //角色标识（super_admin / operator / viewer）
	UsedBy             string `json:"usedBy"`             //使用人备注说明
	MustChangePassword bool   `json:"mustChangePassword"` //是否需要提醒修改初始密码
	Disabled           bool   `json:"disabled"`           //是否已停用
	CreatedAt          int64  `json:"createdAt"`          //创建时间戳（毫秒）
	LastLoginAt        int64  `json:"lastLoginAt"`        //最近登录时间戳（毫秒）
}
