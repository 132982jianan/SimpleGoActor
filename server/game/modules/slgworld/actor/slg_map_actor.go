package actor

import "simplegoactor/server/common/actor"

/*
游戏服单张大地图唯一权威 Actor 类型别名（管理全图实体、部队、2Hz 行军与 30×30 内存九宫格 AOI）
*/
type SlgMapActor = actor.Actor[SlgMapActorID, *SlgMapActorState]
