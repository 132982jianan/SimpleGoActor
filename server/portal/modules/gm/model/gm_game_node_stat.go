package model

/*
Portal GM 集群状态接口返回的单台游戏服实时负载指标
*/
type GmGameNodeStat struct {
	NodeID        int32  `json:"nodeId"`                  //游戏服节点 ID
	ServerID      int32  `json:"serverId"`                //游戏服业务区服号（含 KvK 1001）
	ServerMode    string `json:"serverMode"`              //游戏服运行模式（normal 或 kvk）
	WsURL         string `json:"wsUrl"`                   //客户端公网 WebSocket 直连地址
	RPCAddr       string `json:"rpcAddr"`                 //集群内网 gRPC 通信地址
	Healthy       bool   `json:"healthy"`                 //节点健康状态标记
	OnlinePlayers int32  `json:"onlinePlayers,omitempty"` //当前在线玩家数
	MapObjCount   int32  `json:"mapObjCount,omitempty"`   //大地图持久化对象总数
	ActiveTroops  int32  `json:"activeTroops,omitempty"`  //大地图在途行军部队总数
	ActiveBattles int32  `json:"activeBattles,omitempty"` //当前进行中的实时团战总数
	ActiveRallies int32  `json:"activeRallies,omitempty"` //当前活跃联盟集结房间总数
	ServerTimeMs  int64  `json:"serverTimeMs,omitempty"`  //该游戏服当前逻辑时间戳（毫秒）
}
