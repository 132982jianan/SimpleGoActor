package actor

import "simplegoactor/server/common/actor"

// SlgWorldCoordActor 单 game 进程内大地图全局协调单例 Actor（落点建城/迁城/虚影/路由索引/LOD 战略摘要/雷达搜索）
type SlgWorldCoordActor = actor.Actor[SlgWorldCoordActorID, *SlgWorldCoordActorState]
