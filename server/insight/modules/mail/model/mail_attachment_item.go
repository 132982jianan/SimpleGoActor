package model

/*
邮件附件道具条目
*/
type MailAttachmentItem struct {
	ItemID int32 `json:"itemId"` //道具 ID
	Count  int64 `json:"count"`  //道具数量
}
