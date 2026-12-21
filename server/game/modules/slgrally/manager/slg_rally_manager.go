package manager

import (
	"encoding/json"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db/subdoc"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
)

const (
	RallyOpCreate     int32 = 1
	RallyOpJoin       int32 = 2
	RallyOpArrive     int32 = 3
	RallyOpKickCancel int32 = 4
	RallyOpTick       int32 = 5
	RallyOpQuery      int32 = 6
)

/*
集结发车时回调大地图 Region 生成集结大军的接口（由 SlgRegionService 自动注入）
*/
type RallyLaunchCallback interface {
	PostLaunchRallyArmy(launch RallyLaunchPayload)
}

/*
集结到期发车合成的大军载荷
*/
type RallyLaunchPayload struct {
	RallyID        int64                      `json:"rallyId"`        //联盟集结房间唯一 ID
	AllianceID     int64                      `json:"allianceId"`     //联盟唯一 ID
	AllianceTag    string                     `json:"allianceTag"`    //联盟简称标签（如 KNT）
	HomeSectorID   int32                      `json:"homeSectorId"`   //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeaderPlayerID int64                      `json:"leaderPlayerId"` //集结发起队长玩家 ID
	LeaderName     string                     `json:"leaderName"`     //盟主或集结队长角色昵称
	StartX         int32                      `json:"startX"`         //集结或行军出发点 X 坐标
	StartY         int32                      `json:"startY"`         //集结或行军出发点 Y 坐标
	TargetObjID    int64                      `json:"targetObjId"`    //目标静态地图实体 ID
	TargetTroopID  int64                      `json:"targetTroopId"`  //目标敌方行军部队 ID
	TargetX        int32                      `json:"targetX"`        //目标大地图 X 瓦片坐标
	TargetY        int32                      `json:"targetY"`        //目标大地图 Y 瓦片坐标
	HeroIDs        []int32                    `json:"heroIds"`        //部队或集结携带的统帅 ID 列表（首位为主将）
	MergedUnits    map[int32]int32            `json:"mergedUnits"`    //集结到期发车合并后的大军各兵种总数映射
	AttrSnapshot   subdoc.SlgBattleAttrSnapshot `json:"attrSnapshot"`   //出征时刻固化的部队战斗属性快照
}

/*
在 SlgRallyActor 邮箱内串行仲裁集结全生命周期（绝不吞兵）
*/
type SlgRallyManager struct {
	playerService        *player.PlayerService `inject:""`         //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	rallyLaunchCallback  RallyLaunchCallback   `inject:"optional"` //回调 SlgRegionService 在大地图生成集结大军
	slgRallyProtoManager *SlgRallyProtoManager `inject:""`         //统计集结兵力并组装客户端集结视图 Protobuf
}

/*
功能: SetLaunchCallback 注入集结发车时回调大地图生成集结大军的回调接口
*/
func (slgRallyManager *SlgRallyManager) SetLaunchCallback(cb RallyLaunchCallback) {
	slgRallyManager.rallyLaunchCallback = cb
}

/*
功能: refundMember 集结解散或踢人时将指定成员投入的兵力与统帅安全退还回城
*/
func (slgRallyManager *SlgRallyManager) refundMember(m *rallyactor.RallyMember) {
	if slgRallyManager.playerService == nil || m == nil {
		return
	}
	slgRallyManager.playerService.PostMarchReturn(m.PlayerID, &rpcpb.PlayerMarchReturnAsk{
		TroopId:        0,
		HeroIds:        m.HeroIDs,
		SurvivedTroops: m.Units,
	})
}

/*
功能: HandleRallyOp 串行处理集结创建、加入、到达、踢人/解散与到期发车
*/
func (slgRallyManager *SlgRallyManager) HandleRallyOp(
	slgRallyActor *rallyactor.SlgRallyActor,
	ask *rpcpb.SlgRallyOpAsk,
) (*rpcpb.SlgRallyOpAnswer, error) {
	state := slgRallyActor.State

	switch ask.GetOpType() {
	case RallyOpCreate:
		var req struct {
			RallyID        int64                      `json:"rallyId"`
			ServerID       int32                      `json:"serverId"`
			AllianceID     int64                      `json:"allianceId"`
			AllianceTag    string                     `json:"allianceTag"`
			HomeSectorID   int32                      `json:"homeSectorId"`
			LeaderPlayerID int64                      `json:"leaderPlayerId"`
			LeaderName     string                     `json:"leaderName"`
			LeaderCityX    int32                      `json:"leaderCityX"`
			LeaderCityY    int32                      `json:"leaderCityY"`
			TargetObjID    int64                      `json:"targetObjId"`
			TargetTroopID  int64                      `json:"targetTroopId"`
			TargetName     string                     `json:"targetName"`
			TargetX        int32                      `json:"targetX"`
			TargetY        int32                      `json:"targetY"`
			PrepareSec     int32                      `json:"prepareSec"`
			MaxTroops      int32                      `json:"maxTroops"`
			HeroIDs        []int32                    `json:"heroIds"`
			Units          map[int32]int32            `json:"units"`
			AttrSnapshot   subdoc.SlgBattleAttrSnapshot `json:"attrSnapshot"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		prepSec := req.PrepareSec
		if prepSec != 60 && prepSec != 180 && prepSec != 300 {
			prepSec = 60
		}
		maxTroops := req.MaxTroops
		if maxTroops < 10000 {
			maxTroops = 20000
		}
		var leaderCount int32
		for _, c := range req.Units {
			leaderCount += c
		}

		state.RallyID = req.RallyID
		state.ServerID = req.ServerID
		state.AllianceID = req.AllianceID
		state.AllianceTag = req.AllianceTag
		state.HomeSectorID = req.HomeSectorID
		state.LeaderPlayerID = req.LeaderPlayerID
		state.LeaderName = req.LeaderName
		state.LeaderCityX = req.LeaderCityX
		state.LeaderCityY = req.LeaderCityY
		state.TargetObjID = req.TargetObjID
		state.TargetTroopID = req.TargetTroopID
		state.TargetName = req.TargetName
		state.TargetX = req.TargetX
		state.TargetY = req.TargetY
		state.State = 1
		state.LaunchTimeMs = clock.NowMillis() + int64(prepSec)*1000
		state.MaxTroops = maxTroops
		state.Members = map[int64]*rallyactor.RallyMember{
			req.LeaderPlayerID: {
				PlayerID:     req.LeaderPlayerID,
				Nickname:     req.LeaderName,
				HeroIDs:      req.HeroIDs,
				Units:        req.Units,
				TroopCount:   leaderCount,
				HomeCityX:    req.LeaderCityX,
				HomeCityY:    req.LeaderCityY,
				Arrived:      true,
				AttrSnapshot: req.AttrSnapshot,
			},
		}
		state.MemberOrder = []int64{req.LeaderPlayerID}
		raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
		return &rpcpb.SlgRallyOpAnswer{Ok: true, Payload: raw}, nil

	case RallyOpJoin:
		if state.State != 1 {
			return &rpcpb.SlgRallyOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
		}
		var req struct {
			PlayerID     int64                      `json:"playerId"`
			Nickname     string                     `json:"nickname"`
			AllianceID   int64                      `json:"allianceId"`
			HeroIDs      []int32                    `json:"heroIds"`
			Units        map[int32]int32            `json:"units"`
			HomeCityX    int32                      `json:"homeCityX"`
			HomeCityY    int32                      `json:"homeCityY"`
			AttrSnapshot subdoc.SlgBattleAttrSnapshot `json:"attrSnapshot"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.AllianceID != state.AllianceID {
			return &rpcpb.SlgRallyOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
		}
		var joinCount int32
		for _, c := range req.Units {
			joinCount += c
		}
		if slgRallyManager.slgRallyProtoManager.TotalRallyTroops(state)+joinCount > state.MaxTroops {
			return &rpcpb.SlgRallyOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_FULL)}, nil
		}
		if existing, ok := state.Members[req.PlayerID]; ok {
			for uID, c := range req.Units {
				existing.Units[uID] += c
			}
			existing.TroopCount += joinCount
			existing.Arrived = true
		} else {
			state.Members[req.PlayerID] = &rallyactor.RallyMember{
				PlayerID:     req.PlayerID,
				Nickname:     req.Nickname,
				HeroIDs:      req.HeroIDs,
				Units:        req.Units,
				TroopCount:   joinCount,
				HomeCityX:    req.HomeCityX,
				HomeCityY:    req.HomeCityY,
				Arrived:      true,
				AttrSnapshot: req.AttrSnapshot,
			}
			state.MemberOrder = append(state.MemberOrder, req.PlayerID)
		}
		raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
		return &rpcpb.SlgRallyOpAnswer{Ok: true, Payload: raw}, nil

	case RallyOpArrive:
		var req struct {
			PlayerID int64 `json:"playerId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		m := state.Members[req.PlayerID]
		if m == nil {
			return &rpcpb.SlgRallyOpAnswer{Ok: false}, nil
		}
		if state.State != 1 {
			// 迟到自动退兵零吞兵
			delete(state.Members, req.PlayerID)
			slgRallyManager.refundMember(m)
			return &rpcpb.SlgRallyOpAnswer{Ok: false}, nil
		}
		m.Arrived = true
		return &rpcpb.SlgRallyOpAnswer{Ok: true}, nil

	case RallyOpKickCancel:
		if state.State != 1 {
			return &rpcpb.SlgRallyOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NOT_FOUND)}, nil
		}
		var req struct {
			OperatorID int64 `json:"operatorId"`
			CancelAll  bool  `json:"cancelAll"`
			TargetID   int64 `json:"targetId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.OperatorID != state.LeaderPlayerID {
			return &rpcpb.SlgRallyOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION)}, nil
		}
		if req.CancelAll {
			state.State = 4
			for _, pid := range state.MemberOrder {
				if m, ok := state.Members[pid]; ok {
					slgRallyManager.refundMember(m)
				}
			}
			state.Members = map[int64]*rallyactor.RallyMember{}
			raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
			slgRallyActor.Close()
			return &rpcpb.SlgRallyOpAnswer{Ok: true, Payload: raw}, nil
		}
		if req.TargetID == state.LeaderPlayerID {
			return &rpcpb.SlgRallyOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
		}
		if m, ok := state.Members[req.TargetID]; ok {
			delete(state.Members, req.TargetID)
			slgRallyManager.refundMember(m)
		}
		raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
		return &rpcpb.SlgRallyOpAnswer{Ok: true, Payload: raw}, nil

	case RallyOpTick:
		if state.State == 1 && clock.NowMillis() >= state.LaunchTimeMs {
			state.State = 2
			mergedUnits := make(map[int32]int32)
			leader := state.Members[state.LeaderPlayerID]
			for _, pid := range state.MemberOrder {
				m, ok := state.Members[pid]
				if !ok {
					continue
				}
				if !m.Arrived {
					slgRallyManager.refundMember(m)
					delete(state.Members, pid)
					continue
				}
				for uID, c := range m.Units {
					mergedUnits[uID] += c
				}
			}
			if slgRallyManager.rallyLaunchCallback != nil && leader != nil && len(mergedUnits) > 0 {
				slgRallyManager.rallyLaunchCallback.PostLaunchRallyArmy(RallyLaunchPayload{
					RallyID:        state.RallyID,
					AllianceID:     state.AllianceID,
					AllianceTag:    state.AllianceTag,
					HomeSectorID:   state.HomeSectorID,
					LeaderPlayerID: state.LeaderPlayerID,
					LeaderName:     state.LeaderName,
					StartX:         state.LeaderCityX,
					StartY:         state.LeaderCityY,
					TargetObjID:    state.TargetObjID,
					TargetTroopID:  state.TargetTroopID,
					TargetX:        state.TargetX,
					TargetY:        state.TargetY,
					HeroIDs:        leader.HeroIDs,
					MergedUnits:    mergedUnits,
					AttrSnapshot:   leader.AttrSnapshot,
				})
			}
			slgRallyActor.Close()
		}
		return &rpcpb.SlgRallyOpAnswer{Ok: true}, nil

	case RallyOpQuery:
		raw, _ := proto.Marshal(slgRallyManager.slgRallyProtoManager.ToRallyInfoProto(state))
		return &rpcpb.SlgRallyOpAnswer{Ok: true, Payload: raw}, nil
	}

	return &rpcpb.SlgRallyOpAnswer{Ok: false}, nil
}

/*
功能: HandleRallyShutdown 优雅停服时安全退还集结内全部兵力并关闭 SlgRallyActor
*/
func (slgRallyManager *SlgRallyManager) HandleRallyShutdown(slgRallyActor *rallyactor.SlgRallyActor) (*rpcpb.SlgRallyShutdownAnswer, error) {
	if slgRallyActor.State != nil && slgRallyActor.State.State == 1 {
		for _, m := range slgRallyActor.State.Members {
			slgRallyManager.refundMember(m)
		}
	}
	slgRallyActor.Close()
	return &rpcpb.SlgRallyShutdownAnswer{Ok: true}, nil
}
