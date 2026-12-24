package model

/*
单个集群节点的实时运行态与大地图负载监控项
*/
type NodeRuntimeItem struct {
	Kind              string  `json:"kind"`              //节点类型（portal/game/alliance/center/insight）
	NodeID            int32   `json:"nodeId"`            //实例端口槽位 ID
	RoutingID         int32   `json:"routingId"`         //服务发现路由 ID（game 为 serverId）
	ServerMode        string  `json:"serverMode"`        //运行模式（normal/kvk）
	ProcessName       string  `json:"processName"`       //进程逻辑名称
	RPCAddr           string  `json:"rpcAddr"`           //内网 gRPC 地址
	PublicAddr        string  `json:"publicAddr"`        //对外 WS/HTTP 入口地址
	Healthy           bool    `json:"healthy"`           //gRPC 监控探活是否成功
	UptimeMs          int64   `json:"uptimeMs"`          //节点已运行时长（毫秒）
	AllocMB           float64 `json:"allocMB"`           //当前堆分配内存（MB）
	SysMB             float64 `json:"sysMB"`             //向操作系统申请的总内存（MB）
	Goroutines        int32   `json:"goroutines"`        //活跃 Goroutine 数量
	TotalActors       int32   `json:"totalActors"`       //当前存活 Actor 总数
	TotalMailboxDepth int64   `json:"totalMailboxDepth"` //当前全部 Actor 邮箱积压总数
	OnlinePlayers     int32   `json:"onlinePlayers"`     //在线玩家数（仅 game 节点）
	MapObjCount       int32   `json:"mapObjCount"`       //大地图静态对象数（仅 game 节点）
	ActiveTroops      int32   `json:"activeTroops"`      //在途行军部队数（仅 game 节点）
	ActiveBattles     int32   `json:"activeBattles"`     //活跃实时战局数（仅 game 节点）
	ActiveRallies     int32   `json:"activeRallies"`     //活跃集结房间数（仅 game 节点）
}
