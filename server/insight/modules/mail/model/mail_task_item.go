package model

/*
管理后台系统邮件调度任务视图
*/
type MailTaskItem struct {
	TaskID         int64                `json:"taskId"`         //任务唯一 ID
	Title          string               `json:"title"`          //邮件标题
	Content        string               `json:"content"`        //邮件正文
	SendReason     string               `json:"sendReason"`     //发送原因
	Scope          string               `json:"scope"`          //发送范围（roles / sectors / all）
	SectorIDs      []int32              `json:"sectorIds"`      //目标区服 ID 列表
	PlayerIDs      []int64              `json:"playerIds"`      //目标玩家 ID 列表
	OnlyOnline     bool                 `json:"onlyOnline"`     //是否仅发送在线玩家
	MinCastleLevel int32                `json:"minCastleLevel"` //主城等级下限（0=不限）
	MaxCastleLevel int32                `json:"maxCastleLevel"` //主城等级上限（0=不限）
	Attachments    []MailAttachmentItem `json:"attachments"`    //附件道具清单
	ValidityDays   int32                `json:"validityDays"`   //邮件有效期（天）
	PlannedAt      int64                `json:"plannedAt"`      //计划发送时间戳（毫秒）
	Status         string               `json:"status"`         //任务状态（pending / sending / sent / failed / deleted）
	TargetCount    int32                `json:"targetCount"`    //目标收件人数
	SuccessCount   int32                `json:"successCount"`   //投递成功人数
	FailCount      int32                `json:"failCount"`      //投递失败人数
	ErrorMessage   string               `json:"errorMessage"`   //失败说明
	Operator       string               `json:"operator"`       //最后操作人
	SentAt         int64                `json:"sentAt"`         //实际发送完成时间戳（毫秒）
	CreatedAt      int64                `json:"createdAt"`      //创建时间戳（毫秒）
	UpdatedAt      int64                `json:"updatedAt"`      //更新时间戳（毫秒）
}
