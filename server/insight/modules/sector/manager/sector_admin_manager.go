package manager

import (
	"fmt"
	"strings"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/sector/model"
)

/*
区服状态与迁入开关管理器
*/
type SectorAdminManager struct {
	authService *auth.AuthService `inject:""` //记录区服状态修改操作审计日志
}

/*
功能: HandleListSectors 查询全部区服元数据并汇总对应游戏服节点在线状态与实时在线人数
*/
func (sectorAdminManager *SectorAdminManager) HandleListSectors() ([]model.SectorAdminItem, error) {
	if mongo.Db.DbSector == nil {
		return nil, httputil.ServiceUnavailable("global sector db unavailable")
	}
	sectorSchema := mongo.Schema[db.DbSector]()
	docs, err := mongo.Db.DbSector.FindMany(mongo.All[db.DbSector](), mongo.SortBy(mongo.Asc(sectorSchema, &sectorSchema.SectorID)), 200)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	items := make([]model.SectorAdminItem, 0, len(docs))
	for _, sectorDoc := range docs {
		item := model.SectorAdminItem{
			SectorID:        sectorDoc.SectorID,
			Name:            sectorDoc.Name,
			Status:          sectorDoc.Status,
			AllowMigrateIn:  sectorDoc.AllowMigrateIn,
			OpenAtMillis:    sectorDoc.OpenAtMillis,
			RegisteredCount: sectorDoc.RegisteredCount,
		}
		if nodeInfo, ok := rpc.GetHealthyGameNode(sectorDoc.SectorID); ok {
			item.NodeHealthy = true
			item.WsURL = nodeInfo.PublicWSURL()
			if gameStats, statsErr := rpc.CallGame(sectorDoc.SectorID, rpcpb.GameRpcServiceClient.GetNodeStats, &rpcpb.GameGetNodeStatsAsk{}); statsErr == nil && gameStats != nil {
				item.OnlinePlayers = gameStats.GetOnlinePlayers()
			}
		}
		items = append(items, item)
	}
	return items, nil
}

/*
功能: HandleUpdateSectorStatus 更新指定区服的名称、状态或迁入开关并落库审计日志
*/
func (sectorAdminManager *SectorAdminManager) HandleUpdateSectorStatus(
	principal *httputil.AdminPrincipal,
	sectorID int32,
	updateRequest *model.UpdateSectorStatusRequest,
	remoteIP string,
) (*model.SectorAdminItem, error) {
	if sectorID <= 0 {
		return nil, httputil.BadRequest("sectorId 必须为正整数")
	}
	if mongo.Db.DbSector == nil {
		return nil, httputil.ServiceUnavailable("global sector db unavailable")
	}
	sectorDoc, err := mongo.Db.DbSector.FindOne(sectorID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if sectorDoc == nil {
		return nil, httputil.NotFound(fmt.Sprintf("区服 %d 不存在", sectorID))
	}

	if updateRequest.Status != nil {
		statusVal := *updateRequest.Status
		if statusVal < 1 || statusVal > 3 {
			return nil, httputil.BadRequest("区服状态仅支持 1(流畅) / 2(繁忙) / 3(维护)")
		}
		sectorDoc.Status = statusVal
	}
	if updateRequest.AllowMigrateIn != nil {
		sectorDoc.AllowMigrateIn = *updateRequest.AllowMigrateIn
	}
	if updateRequest.Name != nil && strings.TrimSpace(*updateRequest.Name) != "" {
		sectorDoc.Name = strings.TrimSpace(*updateRequest.Name)
	}

	if err := mongo.Db.DbSector.Replace(sectorID, sectorDoc); err != nil {
		sectorAdminManager.authService.RecordAuditLog(principal.Username, "sector", "sector.update", fmt.Sprintf("sector-%d", sectorID), err.Error(), false, err.Error(), remoteIP)
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	summary := fmt.Sprintf("name=%s status=%d allowMigrateIn=%v", sectorDoc.Name, sectorDoc.Status, sectorDoc.AllowMigrateIn)
	sectorAdminManager.authService.RecordAuditLog(principal.Username, "sector", "sector.update", fmt.Sprintf("sector-%d", sectorID), summary, true, "ok", remoteIP)

	item := &model.SectorAdminItem{
		SectorID:        sectorDoc.SectorID,
		Name:            sectorDoc.Name,
		Status:          sectorDoc.Status,
		AllowMigrateIn:  sectorDoc.AllowMigrateIn,
		OpenAtMillis:    sectorDoc.OpenAtMillis,
		RegisteredCount: sectorDoc.RegisteredCount,
	}
	if nodeInfo, ok := rpc.GetHealthyGameNode(sectorDoc.SectorID); ok {
		item.NodeHealthy = true
		item.WsURL = nodeInfo.PublicWSURL()
	}
	return item, nil
}
