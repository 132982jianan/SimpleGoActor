package model

/*
Luban 道具选项（供前端邮件附件选择器展示）
*/
type MailItemOption struct {
	ItemID  int32  `json:"itemId"`  //道具 ID
	Name    string `json:"name"`    //道具名称
	Quality int32  `json:"quality"` //品阶
}
