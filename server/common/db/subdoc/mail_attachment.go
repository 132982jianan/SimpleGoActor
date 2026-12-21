package subdoc

/*
邮件道具附件
*/
type MailAttachment struct {
	ItemID int32 `bson:"item_id" json:"itemId"` //道具配置 ID
	Count  int64 `bson:"count" json:"count"`    //道具数量
}
