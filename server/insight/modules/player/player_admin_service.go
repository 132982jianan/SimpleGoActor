package player

import (
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/player/manager"
	"simplegoactor/server/insight/modules/player/model"
)

/*
Insight 跨服玩家查询与发奖对外唯一服务入口
*/
type PlayerAdminService struct {
	playerAdminManager *manager.PlayerAdminManager `inject:""` //处理跨服玩家检索与 GM 发奖
}

/*
功能: HandleSearchPlayers 按账号、玩家 ID 或区服号查询玩家摘要
*/
func (playerAdminService *PlayerAdminService) HandleSearchPlayers(adminContext *httputil.AdminContext) ([]model.PlayerSummaryItem, error) {
	return playerAdminService.playerAdminManager.HandleSearchPlayers(
		adminContext.Query("account"),
		adminContext.QueryInt64("playerId", 0),
		int32(adminContext.QueryInt("serverId", 0)),
	)
}

/*
功能: HandleGrantPlayer 给目标玩家发放资源、道具、兵力或体力
*/
func (playerAdminService *PlayerAdminService) HandleGrantPlayer(
	adminContext *httputil.AdminContext,
	grantRequest *model.PlayerGrantRequest,
) (*model.PlayerGrantResponse, error) {
	return playerAdminService.playerAdminManager.HandleGrantPlayer(adminContext.Principal, grantRequest, adminContext.RemoteIP)
}
