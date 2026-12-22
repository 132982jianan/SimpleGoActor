package manager

import (
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
)

/*
全局跨服邮件数据的客户端 Protobuf 视图组装管理器
*/
type MailProtoManager struct{}

/*
功能: ToClientMailItem 将 MongoDB 邮件持久化文档转换为客户端协议邮件条目结构
*/
func (mailProtoManager *MailProtoManager) ToClientMailItem(mailDoc *db.DbMail) *clientpb.MailItem {
	// 1. 转换邮件附件道具列表为客户端 ItemStack 切片
	attachments := make([]*clientpb.ItemStack, 0, len(mailDoc.Attachments))
	for _, attachment := range mailDoc.Attachments {
		attachments = append(attachments, &clientpb.ItemStack{ItemId: attachment.ItemID, Count: attachment.Count})
	}

	// 2. 组装完整的客户端 MailItem 协议结构返回
	return &clientpb.MailItem{
		MailId:      mailDoc.MailID,
		Category:    clientpb.MailCategory(mailDoc.Category),
		Title:       mailDoc.Title,
		Content:     mailDoc.Content,
		ReportJson:  mailDoc.ReportJSON,
		Attachments: attachments,
		Read:        mailDoc.Read,
		Claimed:     mailDoc.Claimed,
		CreatedAt:   mailDoc.CreatedAt,
		ExpireAt:    mailDoc.ExpireAt,
	}
}
