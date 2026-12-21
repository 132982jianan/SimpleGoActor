package sector

import (
	"simplegoactor/server/portal/modules/sector/manager"
	"simplegoactor/server/portal/modules/sector/model"
)

/*
Portal 选服路由领域对外唯一服务入口
*/
type SectorService struct {
	sectorManager *manager.SectorManager `inject:""` //执行默认区服初始化、角色摘要匹配与直连路由组装逻辑
}

/*
功能: HandleGetSectors 查询指定账号对应的区服列表、角色状态与直连 WS 地址
*/
func (sectorService *SectorService) HandleGetSectors(rawAccount string) *model.SectorsResponse {
	return sectorService.sectorManager.HandleGetSectors(rawAccount)
}
