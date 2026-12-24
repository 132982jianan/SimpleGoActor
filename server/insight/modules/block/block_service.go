package block

import (
	"strconv"

	"simplegoactor/server/insight/modules/block/manager"
	"simplegoactor/server/insight/modules/block/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight 封禁与禁言领域对外唯一服务入口
*/
type BlockService struct {
	blockManager *manager.BlockManager `inject:""` //执行账号/角色/IP 封禁、禁言、解封与日志检索
}

/*
功能: HandleListActiveBlocks 查询当前生效中的封禁与禁言列表
*/
func (blockService *BlockService) HandleListActiveBlocks(adminContext *httputil.AdminContext) (*model.BlockPageResponse, error) {
	return blockService.blockManager.HandleQueryBlocks(parseBlockQuery(adminContext, true))
}

/*
功能: HandleListBlockLogs 查询全量历史封禁与解封操作记录
*/
func (blockService *BlockService) HandleListBlockLogs(adminContext *httputil.AdminContext) (*model.BlockPageResponse, error) {
	return blockService.blockManager.HandleQueryBlocks(parseBlockQuery(adminContext, false))
}

/*
功能: HandleCreateBlock 新增封号或禁言记录
*/
func (blockService *BlockService) HandleCreateBlock(adminContext *httputil.AdminContext, requestBody *model.CreateBlockRequest) (*model.BlockItem, error) {
	return blockService.blockManager.HandleCreateBlock(adminContext.Principal, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleRemoveBlock 解除指定封禁或禁言记录
*/
func (blockService *BlockService) HandleRemoveBlock(adminContext *httputil.AdminContext, requestBody *model.RemoveBlockRequest) (*model.BlockItem, error) {
	blockID, err := strconv.ParseInt(adminContext.Request.PathValue("id"), 10, 64)
	if err != nil || blockID <= 0 {
		return nil, httputil.BadRequest("非法的封禁记录 ID")
	}
	return blockService.blockManager.HandleRemoveBlock(adminContext.Principal, blockID, requestBody, adminContext.RemoteIP)
}

/*
功能: parseBlockQuery 解析封禁列表与历史日志的统一 URL 查询参数
*/
func parseBlockQuery(adminContext *httputil.AdminContext, onlyActive bool) model.BlockQuery {
	queryValues := adminContext.Request.URL.Query()
	return model.BlockQuery{
		TargetType: queryValues.Get("targetType"),
		BlockType:  queryValues.Get("blockType"),
		Keyword:    queryValues.Get("keyword"),
		OnlyActive: onlyActive,
		Page:       httputil.QueryInt(adminContext.Request, "page", 1),
		PageSize:   httputil.QueryInt(adminContext.Request, "pageSize", 20),
	}
}
