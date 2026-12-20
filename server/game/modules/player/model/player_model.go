package model

import (
	"time"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
)

var shanghaiLocation = loadShanghaiLocation()

func loadShanghaiLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return location
}

// ShanghaiTodayString 返回当前上海时区自然日字符串（YYYY-MM-DD）
func ShanghaiTodayString() string {
	return time.Now().In(shanghaiLocation).Format("2006-01-02")
}

// PlayerModel 玩家在线内存领域模型（由 PlayerActor 独占读写，天然无锁）
type PlayerModel struct {
	PlayerID     int64
	Account      string
	SectorID     int32
	Nickname     string
	Beans        int64
	Score        int32
	WinCount     int32
	LoseCount    int32
	DrawCount    int32
	LastClaimDay string
	CreatedAt    int64
	UpdatedAt    int64
}

// FromDoc 从 MongoDB 玩家文档构建内存模型
func FromDoc(playerDoc *db.PlayerDoc) *PlayerModel {
	return &PlayerModel{
		PlayerID:     playerDoc.PlayerID,
		Account:      playerDoc.Account,
		SectorID:     playerDoc.SectorID,
		Nickname:     playerDoc.Nickname,
		Beans:        playerDoc.Beans,
		Score:        playerDoc.Score,
		WinCount:     playerDoc.WinCount,
		LoseCount:    playerDoc.LoseCount,
		DrawCount:    playerDoc.DrawCount,
		LastClaimDay: playerDoc.LastClaimDay,
		CreatedAt:    playerDoc.CreatedAt,
		UpdatedAt:    playerDoc.UpdatedAt,
	}
}

// ToDoc 转换为 MongoDB 存盘文档
func (playerModel *PlayerModel) ToDoc() *db.PlayerDoc {
	return &db.PlayerDoc{
		PlayerID:     playerModel.PlayerID,
		Account:      playerModel.Account,
		SectorID:     playerModel.SectorID,
		Nickname:     playerModel.Nickname,
		Beans:        playerModel.Beans,
		Score:        playerModel.Score,
		WinCount:     playerModel.WinCount,
		LoseCount:    playerModel.LoseCount,
		DrawCount:    playerModel.DrawCount,
		LastClaimDay: playerModel.LastClaimDay,
		CreatedAt:    playerModel.CreatedAt,
		UpdatedAt:    playerModel.UpdatedAt,
	}
}

// ToBrief 构造对外展示的玩家简要信息
func (playerModel *PlayerModel) ToBrief() *clientpb.PlayerBrief {
	return &clientpb.PlayerBrief{
		PlayerId: playerModel.PlayerID,
		Nickname: playerModel.Nickname,
		Score:    playerModel.Score,
	}
}

// ToPlayerInfoPush 构造全量玩家档案推送协议
func (playerModel *PlayerModel) ToPlayerInfoPush(matching bool, roomID int64) *clientpb.PlayerInfoPush {
	todayDay := ShanghaiTodayString()
	return &clientpb.PlayerInfoPush{
		PlayerId:      playerModel.PlayerID,
		Account:       playerModel.Account,
		Nickname:      playerModel.Nickname,
		Beans:         playerModel.Beans,
		Score:         playerModel.Score,
		WinCount:      playerModel.WinCount,
		LoseCount:     playerModel.LoseCount,
		DrawCount:     playerModel.DrawCount,
		LastClaimDay:  playerModel.LastClaimDay,
		CanClaimToday: playerModel.LastClaimDay != todayDay,
		Matching:      matching,
		RoomId:        roomID,
	}
}
