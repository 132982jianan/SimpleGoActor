package nodestatus

import (
	"strconv"

	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/nodestatus/manager"
	"simplegoactor/server/insight/modules/nodestatus/model"
)

/*
全集群节点监控与 Actor 运行统计对外唯一服务入口
*/
type NodeStatusService struct {
	nodeStatusManager *manager.NodeStatusManager `inject:""` //并发采集全集群各节点运行态与 Actor 统计
}

/*
功能: HandleListNodes 返回全集群在线节点运行指标列表
*/
func (nodeStatusService *NodeStatusService) HandleListNodes(_ *httputil.AdminContext) ([]model.NodeRuntimeItem, error) {
	return nodeStatusService.nodeStatusManager.HandleListNodes(), nil
}

/*
功能: HandleGetNodeActors 解析路径参数并返回指定节点的 Actor 分组明细统计
*/
func (nodeStatusService *NodeStatusService) HandleGetNodeActors(adminContext *httputil.AdminContext) (*model.NodeActorsResponse, error) {
	routingID, err := strconv.ParseInt(adminContext.PathParam("routingId"), 10, 32)
	if err != nil {
		return nil, httputil.BadRequest("routingId 格式非法")
	}
	return nodeStatusService.nodeStatusManager.HandleGetNodeActors(adminContext.PathParam("kind"), int32(routingID))
}
