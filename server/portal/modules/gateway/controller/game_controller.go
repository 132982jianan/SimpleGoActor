package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/subdoc"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

/*
Portal 选服列表接口返回的单区服状态与直连网关视图
*/
type sectorItemResp struct {
	SectorID        int32  `json:"sectorId"`              //逻辑区服 ID（常规服 1~5）
	Name            string `json:"name"`                  //实体、角色、联盟或赛季名称
	Status          int32  `json:"status"`                //区服或节点健康状态描述
	AllowMigrateIn  bool   `json:"allowMigrateIn"`        //是否允许外服玩家永久迁入本服
	RegisteredCount int32  `json:"registeredCount"`       //该区服累计注册玩家数
	Healthy         bool   `json:"healthy"`               //Healthy 字段数据
	HasRole         bool   `json:"hasRole"`               //HasRole 字段数据
	PlayerID        string `json:"playerId,omitempty"`    //玩家唯一 ID
	Nickname        string `json:"nickname,omitempty"`    //玩家角色昵称
	CastleLevel     int32  `json:"castleLevel,omitempty"` //CastleLevel 字段数据
	Power           int64  `json:"power,omitempty"`       //综合战力数值
	CurrentServerID int32  `json:"currentServerId"`       //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	InKvk           bool   `json:"inKvk"`                 //InKvk 字段数据
	ConnectWsURL    string `json:"connectWsUrl"`          //ConnectWsURL 字段数据
}

/*
Portal 选服列表接口响应载荷
*/
type sectorsResp struct {
	Account      string           `json:"account"`      //玩家登录账号名
	ServerTimeMs int64            `json:"serverTimeMs"` //服务器当前权威逻辑时钟时间戳（毫秒）
	ClusterReady bool             `json:"clusterReady"` //ClusterReady 字段数据
	Sectors      []sectorItemResp `json:"sectors"`      //Portal 返回的可选区服清单
}

/*
Portal 账号登录校验接口响应载荷
*/
type accountLoginResp struct {
	Ok           bool   `json:"ok"`           //账号登录校验是否成功
	Account      string `json:"account"`      //已确认登录的账号名
	ServerTimeMs int64  `json:"serverTimeMs"` //服务器当前权威逻辑时钟时间戳（毫秒）
	ClusterReady bool   `json:"clusterReady"` //集群核心节点是否均已健康在线
}

/*
Portal HTTP 接口通用错误响应载荷
*/
type errorResp struct {
	Code    int    `json:"code"`    //业务响应错误码
	Message string `json:"message"` //入盟申请附言或提示消息
}

/*
Portal 对外 HTTP 控制器：提供一服一进程选服路由（/api/sectors）、健康检查与 GM 调试接口（/api/gm/*）
*/
type GameController struct {
	cluster *rpc.Cluster `inject:""` //发起跨进程同步或异步 gRPC 调用（Game/Alliance/Center）
}

/*
功能: RegisterRoutes 注册 Portal 全部 HTTP 路由
*/
func (gameController *GameController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("/health", gameController.withCORS(gameController.handleHealth))
	serveMux.HandleFunc("/api/account/login", gameController.withCORS(gameController.handleAccountLogin))
	serveMux.HandleFunc("/api/sectors", gameController.withCORS(gameController.handleGetSectors))
	serveMux.HandleFunc("/api/gm/clock/advance", gameController.withCORS(gameController.handleGmClockAdvance))
	serveMux.HandleFunc("/api/gm/kvk/advance", gameController.withCORS(gameController.handleGmKvkAdvance))
	serveMux.HandleFunc("/api/gm/player/grant", gameController.withCORS(gameController.handleGmPlayerGrant))
	serveMux.HandleFunc("/api/gm/cluster/status", gameController.withCORS(gameController.handleGmClusterStatus))
}

/*
功能: withCORS 为 Portal HTTP 路由中间件注入跨域访问（CORS）响应头
*/
func (gameController *GameController) withCORS(nextHandler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if request.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		nextHandler(writer, request)
	}
}

/*
功能: writeJSON 将响应结构体序列化为 JSON 并写入 HTTP ResponseWriter
*/
func writeJSON(writer http.ResponseWriter, statusCode int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(statusCode)
	_ = json.NewEncoder(writer).Encode(payload)
}

/*
功能: handleHealth 处理 Portal 节点 HTTP /health 健康探针请求
*/
func (gameController *GameController) handleHealth(writer http.ResponseWriter, _ *http.Request) {
	clusterReady := gameController.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter)
	writeJSON(writer, http.StatusOK, map[string]any{
		"status":       "ok",
		"clusterReady": clusterReady,
		"serverTimeMs": clock.NowMillis(),
	})
}

/*
功能: ensureDefaultSectors 初始化并确保 1服~5服 默认区服元数据落库且按区服ID升序返回
*/
func (gameController *GameController) ensureDefaultSectors() []*db.DbSector {
	nowMs := clock.NowMillis()
	defaults := []*db.DbSector{
		{SectorID: 1, Name: "1服 · 荣耀王国", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 2, Name: "2服 · 苍穹帝国", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 3, Name: "3服 · 烈焰圣域", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 4, Name: "4服 · 冰霜北境", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 5, Name: "5服 · 星辰远征", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
	}
	if mongo.Db.DbSector == nil {
		return defaults
	}
	existing, err := mongo.Db.DbSector.FindMany(map[string]any{}, nil, 100)
	existsMap := make(map[int32]*db.DbSector, len(existing))
	if err == nil {
		for _, s := range existing {
			existsMap[s.SectorID] = s
		}
	}
	for _, sector := range defaults {
		if _, ok := existsMap[sector.SectorID]; !ok {
			_, _ = mongo.Db.DbSector.Insert(sector)
			existsMap[sector.SectorID] = sector
		}
	}
	out := make([]*db.DbSector, 0, len(existsMap))
	for _, s := range existsMap {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SectorID < out[j].SectorID })
	return out
}

/*
功能: handleAccountLogin POST /api/account/login 独立账号登录校验协议（确认账号并初始化全局账号档，随后由前端单独请求 /api/sectors 拉取区服与角色列表）
*/
func (gameController *GameController) handleAccountLogin(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, errorResp{Code: http.StatusMethodNotAllowed, Message: "仅支持 POST 请求"})
		return
	}
	var reqBody struct {
		Account string `json:"account"`
	}
	if err := json.NewDecoder(request.Body).Decode(&reqBody); err != nil {
		writeJSON(writer, http.StatusBadRequest, errorResp{Code: http.StatusBadRequest, Message: "JSON 参数解析失败"})
		return
	}
	accountName := strings.TrimSpace(reqBody.Account)
	if accountName == "" || len(accountName) > 32 {
		writeJSON(writer, http.StatusBadRequest, errorResp{Code: http.StatusBadRequest, Message: "请输入 1~32 字符的有效账号名"})
		return
	}

	nowMs := clock.NowMillis()
	if mongo.Db.DbAccount != nil {
		existing, err := mongo.Db.DbAccount.FindOne(accountName)
		if err == nil && existing == nil {
			_, _ = mongo.Db.DbAccount.Insert(&db.DbAccount{
				Account:   accountName,
				Players:   []subdoc.AccountRole{},
				CreatedAt: nowMs,
				UpdatedAt: nowMs,
			})
		}
	}

	serverTimeMs := nowMs
	if clockAns, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{}); err == nil && clockAns != nil {
		clock.SetOffsetMillis(clockAns.GetOffsetMs())
		serverTimeMs = clockAns.GetServerTimeMs()
	}

	writeJSON(writer, http.StatusOK, accountLoginResp{
		Ok:           true,
		Account:      accountName,
		ServerTimeMs: serverTimeMs,
		ClusterReady: gameController.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter),
	})
}

/*
功能: handleGetSectors GET /api/sectors?account=xxx 返回常规区服列表、账号在各服角色摘要及直连 WS 地址（若在 KvK 1001 则自动引导至 game1001）
*/
func (gameController *GameController) handleGetSectors(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, errorResp{Code: http.StatusMethodNotAllowed, Message: "仅支持 GET 请求"})
		return
	}

	accountName := strings.TrimSpace(request.URL.Query().Get("account"))
	sectors := gameController.ensureDefaultSectors()
	healthyGameNodes := rpc.ListHealthyNodes(etcd.NodeKindGame)
	serverID2NodeMap := make(map[int32]etcd.NodeInfo, len(healthyGameNodes))
	for _, nodeInfo := range healthyGameNodes {
		serverID2NodeMap[nodeInfo.RoutingID()] = nodeInfo
	}

	var dbAccount *db.DbAccount
	if accountName != "" && mongo.Db.DbAccount != nil {
		dbAccount, _ = mongo.Db.DbAccount.FindOne(accountName)
	}

	kvkServerID := config.Global().SlgKvkServerId
	if kvkServerID <= 0 {
		kvkServerID = 1001
	}

	items := make([]sectorItemResp, 0, len(sectors))
	for _, sector := range sectors {
		item := sectorItemResp{
			SectorID:        sector.SectorID,
			Name:            sector.Name,
			Status:          sector.Status,
			AllowMigrateIn:  sector.AllowMigrateIn,
			RegisteredCount: sector.RegisteredCount,
			CurrentServerID: sector.SectorID,
		}

		if dbAccount != nil {
			if role := dbAccount.FindRoleByHomeSector(sector.SectorID); role != nil {
				item.HasRole = true
				item.PlayerID = strconv.FormatInt(role.PlayerID, 10)
				item.Nickname = role.Nickname
				item.CastleLevel = role.CastleLevel
				item.Power = role.Power
				if role.CurrentServerID > 0 {
					item.CurrentServerID = role.CurrentServerID
				}
				if item.CurrentServerID == kvkServerID {
					item.InKvk = true
				}
			}
		}

		targetServerID := item.CurrentServerID
		if targetNode, ok := serverID2NodeMap[targetServerID]; ok {
			item.Healthy = true
			item.ConnectWsURL = targetNode.PublicWSURL()
		} else if homeNode, ok := serverID2NodeMap[sector.SectorID]; ok {
			// 若 KvK 节点暂不可用则兜底展示本服状态
			item.Healthy = !item.InKvk
			item.ConnectWsURL = homeNode.PublicWSURL()
		}
		items = append(items, item)
	}

	serverTimeMs := clock.NowMillis()
	if clockAns, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{}); err == nil && clockAns != nil {
		clock.SetOffsetMillis(clockAns.GetOffsetMs())
		serverTimeMs = clockAns.GetServerTimeMs()
	}

	writeJSON(writer, http.StatusOK, sectorsResp{
		Account:      accountName,
		ServerTimeMs: serverTimeMs,
		ClusterReady: gameController.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter),
		Sectors:      items,
	})
}

/*
功能: handleGmClockAdvance POST /api/gm/clock/advance 全集群逻辑时钟快进或重置
*/
func (gameController *GameController) handleGmClockAdvance(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, errorResp{Code: http.StatusMethodNotAllowed, Message: "仅支持 POST 请求"})
		return
	}
	var reqBody struct {
		DeltaSec int64 `json:"deltaSec"`
		DeltaMs  int64 `json:"deltaMs"`
		Reset    bool  `json:"reset"`
	}
	if err := json.NewDecoder(request.Body).Decode(&reqBody); err != nil {
		writeJSON(writer, http.StatusBadRequest, errorResp{Code: http.StatusBadRequest, Message: "JSON 参数解析失败"})
		return
	}
	deltaMs := reqBody.DeltaMs
	if deltaMs == 0 && reqBody.DeltaSec != 0 {
		deltaMs = reqBody.DeltaSec * 1000
	}

	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.SyncClockAdvance, &rpcpb.CenterSyncClockAdvanceAsk{
		DeltaMs:   deltaMs,
		ResetZero: reqBody.Reset,
	})
	if err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, errorResp{Code: http.StatusServiceUnavailable, Message: err.Error()})
		return
	}
	clock.SetOffsetMillis(ans.GetOffsetMs())
	writeJSON(writer, http.StatusOK, map[string]any{
		"ok":           ans.GetOk(),
		"offsetMs":     ans.GetOffsetMs(),
		"serverTimeMs": ans.GetServerTimeMs(),
	})
}

/*
功能: handleGmKvkAdvance POST /api/gm/kvk/advance GM 一键推进 KvK 赛程阶段
*/
func (gameController *GameController) handleGmKvkAdvance(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, errorResp{Code: http.StatusMethodNotAllowed, Message: "仅支持 POST 请求"})
		return
	}
	var reqBody struct {
		TargetPhase *int32 `json:"targetPhase"`
	}
	_ = json.NewDecoder(request.Body).Decode(&reqBody)
	targetPhase := int32(-1)
	if reqBody.TargetPhase != nil {
		targetPhase = *reqBody.TargetPhase
	}

	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkAdminAdvancePhase, &rpcpb.CenterKvkAdminAdvanceAsk{
		TargetPhase: targetPhase,
	})
	if err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, errorResp{Code: http.StatusServiceUnavailable, Message: err.Error()})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"ok":             ans.GetOk(),
		"phase":          ans.GetPhase(),
		"phaseEndTimeMs": ans.GetPhaseEndTimeMs(),
		"message":        ans.GetMessage(),
	})
}

/*
功能: handleGmPlayerGrant POST /api/gm/player/grant GM 给指定玩家发放四资源、加速卡、移民令、跨服令、兵力与体力
*/
func (gameController *GameController) handleGmPlayerGrant(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, errorResp{Code: http.StatusMethodNotAllowed, Message: "仅支持 POST 请求"})
		return
	}
	var reqBody struct {
		ServerID   int32           `json:"serverId"`
		PlayerID   int64           `json:"playerId"`
		Account    string          `json:"account"`
		Items      map[int32]int64 `json:"items"`
		Troops     map[int32]int32 `json:"troops"`
		AddStamina int32           `json:"addStamina"`
	}
	if err := json.NewDecoder(request.Body).Decode(&reqBody); err != nil {
		writeJSON(writer, http.StatusBadRequest, errorResp{Code: http.StatusBadRequest, Message: "JSON 参数解析失败"})
		return
	}

	targetServerID := reqBody.ServerID
	if targetServerID <= 0 && strings.TrimSpace(reqBody.Account) != "" && mongo.Db.DbAccount != nil {
		if dbAcc, err := mongo.Db.DbAccount.FindOne(strings.TrimSpace(reqBody.Account)); err == nil && dbAcc != nil {
			if dbAcc.OnlineServerID > 0 {
				targetServerID = dbAcc.OnlineServerID
			} else if len(dbAcc.Players) > 0 {
				targetServerID = dbAcc.Players[0].CurrentServerID
			}
			if reqBody.PlayerID == 0 && dbAcc.OnlinePlayerID > 0 {
				reqBody.PlayerID = dbAcc.OnlinePlayerID
			}
		}
	}
	if targetServerID <= 0 {
		targetServerID = 1
	}

	// 默认快捷礼包（如果未传 items 且未传 troops）
	if len(reqBody.Items) == 0 && len(reqBody.Troops) == 0 && reqBody.AddStamina == 0 {
		reqBody.Items = map[int32]int64{
			1001:  500000,
			1002:  500000,
			1003:  300000,
			1004:  200000,
			50001: 20,
			50002: 10,
			50003: 5,
			50011: 10,
			50101: 2,
			50201: 2,
			50202: 2,
			50301: 5,
			50401: 3,
			50402: 3,
			50501: 20,
			50502: 15,
		}
		reqBody.Troops = map[int32]int32{
			11: 3000,
			21: 2000,
			31: 2000,
			41: 2000,
		}
		reqBody.AddStamina = 100
	}

	ans, err := rpc.CallGame(targetServerID, rpcpb.GameRpcServiceClient.GmGrantPlayer, &rpcpb.GameGmGrantPlayerAsk{
		PlayerId:   reqBody.PlayerID,
		Account:    strings.TrimSpace(reqBody.Account),
		Items:      reqBody.Items,
		Troops:     reqBody.Troops,
		AddStamina: reqBody.AddStamina,
	})
	if err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, errorResp{
			Code:    http.StatusServiceUnavailable,
			Message: fmt.Sprintf("调用 game-%d GM 发奖失败: %v", targetServerID, err),
		})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"ok":       ans.GetOk(),
		"serverId": targetServerID,
		"message":  ans.GetMessage(),
	})
}

/*
功能: handleGmClusterStatus GET /api/gm/cluster/status 查看 8 容器集群全部节点健康状态与大地图负载
*/
func (gameController *GameController) handleGmClusterStatus(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, errorResp{Code: http.StatusMethodNotAllowed, Message: "仅支持 GET 请求"})
		return
	}

	games := rpc.ListHealthyNodes(etcd.NodeKindGame)
	alliances := rpc.ListHealthyNodes(etcd.NodeKindAlliance)
	centers := rpc.ListHealthyNodes(etcd.NodeKindCenter)

	gameStats := make([]map[string]any, 0, len(games))
	for _, gameNode := range games {
		entry := map[string]any{
			"nodeId":     gameNode.NodeID,
			"serverId":   gameNode.RoutingID(),
			"serverMode": gameNode.ServerMode,
			"wsUrl":      gameNode.PublicWSURL(),
			"rpcAddr":    fmt.Sprintf("%s:%d", gameNode.PrivateIP, gameNode.PrivateRPCPort),
			"healthy":    true,
		}
		if stats, err := rpc.CallGame(gameNode.RoutingID(), rpcpb.GameRpcServiceClient.GetNodeStats, &rpcpb.GameGetNodeStatsAsk{}); err == nil && stats != nil {
			entry["onlinePlayers"] = stats.GetOnlinePlayers()
			entry["mapObjCount"] = stats.GetMapObjCount()
			entry["activeTroops"] = stats.GetActiveTroops()
			entry["activeBattles"] = stats.GetActiveBattles()
			entry["activeRallies"] = stats.GetActiveRallies()
			entry["serverTimeMs"] = stats.GetServerTimeMs()
		}
		gameStats = append(gameStats, entry)
	}

	var kvkInfo map[string]any
	if kvkAns, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{}); err == nil && kvkAns != nil {
		kvkInfo = map[string]any{
			"seasonId":       kvkAns.GetSeasonId(),
			"seasonName":     kvkAns.GetSeasonName(),
			"phase":          kvkAns.GetPhase(),
			"phaseEndTimeMs": kvkAns.GetPhaseEndTimeMs(),
			"kvkServerId":    kvkAns.GetKvkServerId(),
		}
	}

	writeJSON(writer, http.StatusOK, map[string]any{
		"serverTimeMs": clock.NowMillis(),
		"offsetMs":     clock.OffsetMillis(),
		"games":        gameStats,
		"alliances":    alliances,
		"centers":      centers,
		"kvk":          kvkInfo,
	})
}
