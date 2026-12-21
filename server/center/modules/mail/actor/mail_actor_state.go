package actor

import "simplegoactor/server/common/db"

/*
单个玩家邮箱内存缓存状态
*/
type MailActorState struct {
	Loaded  bool                 //Actor 内存状态是否已从持久化库懒加载完成
	MailMap map[int64]*db.DbMail //玩家邮箱内缓存的有效邮件映射表（邮件 ID -> 邮件文档）
}
