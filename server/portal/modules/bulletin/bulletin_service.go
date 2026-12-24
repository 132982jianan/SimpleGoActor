package bulletin

import (
	"simplegoactor/server/portal/modules/bulletin/manager"
	"simplegoactor/server/portal/modules/bulletin/model"
)

/*
Portal 公告领域对外唯一服务入口
*/
type BulletinService struct {
	bulletinManager *manager.BulletinManager `inject:""` //查询全局当前生效中的登录/滚屏公告
}

/*
功能: HandleGetActiveBulletins 返回指定类型与区服的生效中公告列表
*/
func (bulletinService *BulletinService) HandleGetActiveBulletins(bulletinType int32, sectorID int32) *model.PublicBulletinsResponse {
	return bulletinService.bulletinManager.HandleGetActiveBulletins(bulletinType, sectorID)
}
