package db

import mailsub "simplegoactor/server/common/db/subdoc/mail"

/*
全局跨服战报与系统邮件文档（位于 simplegoactor_global.db_mail）
*/
type DbMail struct {
	MailID      int64 `bson:"_id"`        //邮件唯一 ID
	ReceiverID  int64                     //邮件收件玩家 ID
	Category    int32                     //邮件分类（系统/战报/侦查/采集/联盟）
	Title       string                    //邮件标题
	Content     string                    //文本正文内容
	ReportJSON  string                    //结构化战报或侦查报告 JSON 文本
	Attachments []mailsub.MailAttachment  //邮件附带的道具奖励附件列表
	Read        bool                      //邮件是否已读标记
	Claimed     bool                      //邮件附件是否已领取核销
	CreatedAt   int64                     //记录创建时间戳（毫秒）
	ExpireAt    int64                     //记录或 Token 过期时间戳（毫秒）
}
