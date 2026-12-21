package db

import mailsub "simplegoactor/server/common/db/subdoc/mail"

/*
全局跨服战报与系统邮件文档（位于 simplegoactor_global.db_mail）
*/
type DbMail struct {
	MailID      int64                    `bson:"_id" json:"mailId"`              //邮件唯一 ID
	ReceiverID  int64                    `bson:"receiver_id" json:"receiverId"`  //邮件收件玩家 ID
	Category    int32                    `bson:"category" json:"category"`       //邮件分类（系统/战报/侦查/采集/联盟）
	Title       string                   `bson:"title" json:"title"`             //邮件标题
	Content     string                   `bson:"content" json:"content"`         //文本正文内容
	ReportJSON  string                   `bson:"report_json" json:"reportJson"`  //结构化战报或侦查报告 JSON 文本
	Attachments []mailsub.MailAttachment `bson:"attachments" json:"attachments"` //邮件附带的道具奖励附件列表
	Read        bool                     `bson:"read" json:"read"`               //邮件是否已读标记
	Claimed     bool                     `bson:"claimed" json:"claimed"`         //邮件附件是否已领取核销
	CreatedAt   int64                    `bson:"created_at" json:"createdAt"`    //记录创建时间戳（毫秒）
	ExpireAt    int64                    `bson:"expire_at" json:"expireAt"`      //记录或 Token 过期时间戳（毫秒）
}
