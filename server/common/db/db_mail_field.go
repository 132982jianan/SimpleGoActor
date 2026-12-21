package db

import mailsub "simplegoactor/server/common/db/subdoc/mail"

/*
DbMail 强类型查询与更新字段集合
*/
type DbMailFields struct {
	MailID      Field[DbMail, int64]                    //邮件唯一 ID（主键 _id）
	ReceiverID  Field[DbMail, int64]                    //邮件收件玩家 ID
	Category    Field[DbMail, int32]                    //邮件分类
	Title       Field[DbMail, string]                   //邮件标题
	Content     Field[DbMail, string]                   //邮件正文
	ReportJSON  Field[DbMail, string]                   //战报或侦查报告 JSON 文本
	Attachments Field[DbMail, []mailsub.MailAttachment] //邮件道具附件列表
	Read        Field[DbMail, bool]                     //邮件是否已读
	Claimed     Field[DbMail, bool]                     //邮件附件是否已领取
	CreatedAt   Field[DbMail, int64]                    //记录创建时间戳（毫秒）
	ExpireAt    Field[DbMail, int64]                    //邮件过期时间戳（毫秒）
}

// DbMailField DbMail 强类型字段单例
var DbMailField = DbMailFields{
	MailID:      Field[DbMail, int64]{Name: "_id"},
	ReceiverID:  Field[DbMail, int64]{Name: "ReceiverID"},
	Category:    Field[DbMail, int32]{Name: "Category"},
	Title:       Field[DbMail, string]{Name: "Title"},
	Content:     Field[DbMail, string]{Name: "Content"},
	ReportJSON:  Field[DbMail, string]{Name: "ReportJSON"},
	Attachments: Field[DbMail, []mailsub.MailAttachment]{Name: "Attachments"},
	Read:        Field[DbMail, bool]{Name: "Read"},
	Claimed:     Field[DbMail, bool]{Name: "Claimed"},
	CreatedAt:   Field[DbMail, int64]{Name: "CreatedAt"},
	ExpireAt:    Field[DbMail, int64]{Name: "ExpireAt"},
}
