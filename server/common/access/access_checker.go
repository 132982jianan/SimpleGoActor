package access

import (
	"strconv"
	"strings"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
)

const (
	TargetTypeAccount = "account" //账号维度
	TargetTypeRole    = "role"    //角色维度
	TargetTypeIP      = "ip"      //IP 维度

	BlockTypeLogin = "login" //封号（禁止登录）
	BlockTypeChat  = "chat"  //禁言（禁止聊天）

	SectorStatusMaintenance int32 = 3 //区服维护状态（仅白名单可放行）
)

/*
功能: FindActiveBlock 查询指定目标与封禁类型当前仍在生效的封禁记录（未解封且未过期）
*/
func FindActiveBlock(targetType string, targetValue string, blockType string, nowMs int64) (*db.DbGmBlock, error) {
	if mongo.Db.DbGmBlock == nil {
		return nil, nil
	}
	trimmedValue := strings.TrimSpace(targetValue)
	if trimmedValue == "" {
		return nil, nil
	}
	schema := mongo.Schema[db.DbGmBlock]()
	records, err := mongo.Db.DbGmBlock.FindMany(
		mongo.And(
			mongo.Eq(schema, &schema.TargetType, targetType),
			mongo.Eq(schema, &schema.TargetValue, trimmedValue),
			mongo.Eq(schema, &schema.BlockType, blockType),
			mongo.Eq(schema, &schema.Removed, false),
		),
		mongo.SortBy(mongo.Desc(schema, &schema.CreatedAt)),
		10,
	)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		if IsBlockActive(record, nowMs) {
			return record, nil
		}
	}
	return nil, nil
}

/*
功能: IsBlockActive 判断单条封禁记录在指定时间戳是否生效中
*/
func IsBlockActive(record *db.DbGmBlock, nowMs int64) bool {
	if record == nil || record.Removed {
		return false
	}
	if record.Permanent || record.EndTime <= 0 {
		return true
	}
	return record.EndTime > nowMs
}

/*
功能: CheckLoginBlocked 依次校验账号、角色 ID 与来源 IP 是否命中生效中的封号记录
*/
func CheckLoginBlocked(accountName string, playerID int64, remoteIP string, nowMs int64) (*db.DbGmBlock, error) {
	if accountName != "" {
		if blockDoc, err := FindActiveBlock(TargetTypeAccount, accountName, BlockTypeLogin, nowMs); err != nil || blockDoc != nil {
			return blockDoc, err
		}
	}
	if playerID > 0 {
		if blockDoc, err := FindActiveBlock(TargetTypeRole, strconv.FormatInt(playerID, 10), BlockTypeLogin, nowMs); err != nil || blockDoc != nil {
			return blockDoc, err
		}
	}
	if remoteIP != "" {
		if blockDoc, err := FindActiveBlock(TargetTypeIP, remoteIP, BlockTypeLogin, nowMs); err != nil || blockDoc != nil {
			return blockDoc, err
		}
	}
	return nil, nil
}

/*
功能: CheckChatMuted 校验账号或角色 ID 是否命中生效中的禁言记录
*/
func CheckChatMuted(accountName string, playerID int64, nowMs int64) (*db.DbGmBlock, error) {
	if accountName != "" {
		if blockDoc, err := FindActiveBlock(TargetTypeAccount, accountName, BlockTypeChat, nowMs); err != nil || blockDoc != nil {
			return blockDoc, err
		}
	}
	if playerID > 0 {
		if blockDoc, err := FindActiveBlock(TargetTypeRole, strconv.FormatInt(playerID, 10), BlockTypeChat, nowMs); err != nil || blockDoc != nil {
			return blockDoc, err
		}
	}
	return nil, nil
}

/*
功能: IsWhitelisted 判断账号或来源 IP 是否命中启用且未过期的维护期放行白名单
*/
func IsWhitelisted(accountName string, remoteIP string, nowMs int64) bool {
	if mongo.Db.DbGmWhitelist == nil {
		return false
	}
	if trimmedAccount := strings.TrimSpace(accountName); trimmedAccount != "" {
		if hasActiveWhitelist(TargetTypeAccount, trimmedAccount, nowMs) {
			return true
		}
	}
	if trimmedIP := strings.TrimSpace(remoteIP); trimmedIP != "" {
		if hasActiveWhitelist(TargetTypeIP, trimmedIP, nowMs) {
			return true
		}
	}
	return false
}

/*
功能: IsWhitelistEffective 判断单条白名单记录在指定时间戳是否处于有效放行状态
*/
func IsWhitelistEffective(record *db.DbGmWhitelist, nowMs int64) bool {
	if record == nil || !record.Enabled {
		return false
	}
	if record.ExpireAt <= 0 {
		return true
	}
	return record.ExpireAt > nowMs
}

/*
功能: hasActiveWhitelist 查询指定维度与值的单条白名单记录并校验有效状态
*/
func hasActiveWhitelist(targetType string, targetValue string, nowMs int64) bool {
	schema := mongo.Schema[db.DbGmWhitelist]()
	record, err := mongo.Db.DbGmWhitelist.FindFirst(
		mongo.And(
			mongo.Eq(schema, &schema.TargetType, targetType),
			mongo.Eq(schema, &schema.TargetValue, targetValue),
			mongo.Eq(schema, &schema.Enabled, true),
		),
	)
	if err != nil || record == nil {
		return false
	}
	return IsWhitelistEffective(record, nowMs)
}
