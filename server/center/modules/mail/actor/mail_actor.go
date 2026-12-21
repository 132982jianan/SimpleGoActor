package actor

import "simplegoactor/server/common/actor"

// MailActor 玩家跨服邮件与战报串行管理 Actor（按 playerId 路由，存储于 global.db_mail）
type MailActor = actor.Actor[MailActorID, *MailActorState]
