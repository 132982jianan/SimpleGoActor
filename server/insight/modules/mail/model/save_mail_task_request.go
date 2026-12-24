package model

/*
创建或更新邮件调度任务请求载荷
*/
type SaveMailTaskRequest struct {
	Title          string               `json:"title"`          //邮件标题
	Content        string               `json:"content"`        //邮件正文
	SendReason     string               `json:"sendReason"`     //发送原因
	Scope          string               `json:"scope"`          //发送范围（roles / sectors / all）
	SectorIDs      []int32              `json:"sectorIds"`      //目标区服 ID 列表
	PlayerIDs      []int64              `json:"playerIds"`      //目标玩家 ID 列表
	OnlyOnline     bool                 `json:"onlyOnline"`     //是否仅发送当前在线玩家
	MinCastleLevel int32                `json:"minCastleLevel"` //主城等级下限（0=不限）
	MaxCastleLevel int32                `json:"maxCastleLevel"` //主城等级上限（0=不限）
	Attachments    []MailAttachmentItem `json:"attachments"`    //附件道具清单
	ValidityDays   int32                `json:"validityDays"`   //邮件有效期（天，默认 30）
	PlannedAt      int64                `json:"plannedAt"`      //计划发送时间戳（毫秒）
	SendNow        bool                 `json:"sendNow"`        //是否立即投递
}
