package sector

import (
	"strconv"

	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/sector/manager"
	"simplegoactor/server/insight/modules/sector/model"
)

/*
Insight 区服运维管理对外唯一服务入口
*/
type SectorAdminService struct {
	sectorAdminManager *manager.SectorAdminManager `inject:""` //执行区服列表查询与状态开关修改
}

/*
功能: HandleListSectors 查询全部区服列表与实时在线状态
*/
func (sectorAdminService *SectorAdminService) HandleListSectors(_ *httputil.AdminContext) ([]model.SectorAdminItem, error) {
	return sectorAdminService.sectorAdminManager.HandleListSectors()
}

/*
功能: HandleUpdateSectorStatus 解析区服编号并更新区服的名称、状态与迁入开关
*/
func (sectorAdminService *SectorAdminService) HandleUpdateSectorStatus(
	adminContext *httputil.AdminContext,
	updateRequest *model.UpdateSectorStatusRequest,
) (*model.SectorAdminItem, error) {
	sectorID, err := strconv.ParseInt(adminContext.PathParam("serverId"), 10, 32)
	if err != nil {
		return nil, httputil.BadRequest("serverId 格式非法")
	}
	return sectorAdminService.sectorAdminManager.HandleUpdateSectorStatus(adminContext.Principal, int32(sectorID), updateRequest, adminContext.RemoteIP)
}
