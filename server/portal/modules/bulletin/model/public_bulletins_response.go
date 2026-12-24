package model

/*
Portal 公开生效公告列表响应
*/
type PublicBulletinsResponse struct {
	ServerTimeMs int64                `json:"serverTimeMs"` //服务器当前逻辑时间戳（毫秒）
	Items        []PublicBulletinItem `json:"items"`        //当前生效中的公告列表
}
