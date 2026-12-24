package db

import "simplegoactor/server/common/db/mail"

/*
GM 系统邮件调度任务文档（位于 simplegoactor_insight.db_gm_mail_task，Insight 独占调度与投递）
*/
type DbGmMailTask struct {
	TaskID         int64                 `bson:"_id"` //邮件任务唯一 ID
	Title          string                //邮件标题
	Content        string                //邮件正文内容
	SendReason     string                //发送原因与运营备注
	Scope          string                //发送范围（roles=指定角色 / sectors=指定区服 / all=全服玩家）
	SectorIDs      []int32               //目标区服 ID 列表（scope=sectors 时生效）
	PlayerIDs      []int64               //目标玩家 ID 列表（scope=roles 时生效）
	OnlyOnline     bool                  //是否仅发送给当前在线玩家
	MinCastleLevel int32                 //主城等级下限过滤（0 表示不限）
	MaxCastleLevel int32                 //主城等级上限过滤（0 表示不限）
	Attachments    []mail.MailAttachment //随邮件附带的奖励道具清单
	ValidityDays   int32                 //邮件有效期（天，1~365）
	PlannedAt      int64                 //计划投递时间戳（毫秒，受逻辑时钟驱动）
	Status         string                //任务状态（pending / sending / sent / failed / deleted）
	TargetCount    int32                 //本次任务解析出的目标收件玩家总数
	SuccessCount   int32                 //投递成功玩家数
	FailCount      int32                 //投递失败玩家数
	ErrorMessage   string                //最近一次执行失败原因摘要
	Operator       string                //最后操作人 GM 账号
	SentAt         int64                 //实际完成投递时间戳（毫秒）
	CreatedAt      int64                 //创建时间戳（毫秒）
	UpdatedAt      int64                 //最近更新时间戳（毫秒）
}
