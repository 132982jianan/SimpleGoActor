package util

import "simplegoactor/server/common/proto/clientpb"

const (
	// 宏观沙盘联盟疆域渲染半径（瓦片格）
	AllianceFlagTerritoryRadius int32 = 8  //联盟领地旗帜疆域覆盖半径
	AllianceFortTerritoryRadius int32 = 15 //联盟中心要塞疆域覆盖半径

	// 大地图无极缩放 LOD 层级常量（与 protobuf/client/slg_map.proto SlgViewportSubscribeReq.zoom_lod 对齐）
	ZoomLodTactical int32 = 0 //近景战术视图层级
	ZoomLodCloud    int32 = 1 //中景穿云视图层级
	ZoomLodMacro    int32 = 2 //远景战略沙盘层级

	// 宏观沙盘热点脉冲类型（clientpb.SlgMacroHotspot.HotspotType）
	MacroHotspotWonder   int32 = 1 //中心帝国王座奇观热点
	MacroHotspotPassGate int32 = 2 //跨河咽喉关隘热点
	MacroHotspotAltar    int32 = 3 //增益圣坛热点
	MacroHotspotBattle   int32 = 4 //正在发生实时战斗的脉冲红点
	MacroHotspotMyCity   int32 = 5 //玩家己方主城绿色定位点

	// 行军光轨前端渲染样式（clientpb.SlgMarchLine.LineStyle）
	MarchLineStyleDefault int32 = 1 //常规移动/采集/打怪行军光轨
	MarchLineStyleRally   int32 = 3 //联盟集结主队/参集金色光轨
	MarchLineStyleTrade   int32 = 4 //联盟商队运输绿色光轨
	MarchLineStyleScout   int32 = 5 //高速斥候侦查青色虚线光轨
	MarchLineStyleAttack  int32 = 6 //攻城/兽潮进攻红色警戒光轨

	// 实时战局阵营枚举
	BattleSideAttacker int32 = 1 //实时战局进攻方阵营
	BattleSideDefender int32 = 2 //实时战局防守方阵营

	// 坐标收藏夹操作类型（clientpb.SlgBookmarkOpReq.Op）
	BookmarkOpAdd    int32 = 1 //新增坐标收藏夹条目
	BookmarkOpDelete int32 = 2 //删除指定坐标收藏夹条目

	// 主城基础参数与攻城掠夺规则常量
	CityDefaultFootprint     int32 = 2              //玩家主城占地边长（2×2 格）
	CityDefaultMaxWallHP     int32 = 5000           //玩家主城默认城防耐久上限
	CitySiegeWallDamage      int32 = 2500           //单次攻城胜利扣减的城防耐久
	CitySiegeBurnDurationMs  int64 = 30 * 60 * 1000 //攻城胜利触发的主城燃烧持续时间（30 分钟）
	MonsterLeashRadiusX100   int32 = 1000           //野怪/巨龙 Boss 脱战拉扯半径（10 格，放大 100 倍）
	BuildCompletePermille    int32 = 1000           //联盟建筑建造完成度千分比上限（100%）
	AllianceTradeTaxRatePct  int64 = 95             //联盟商队运输扣除 5% 税率后的实到百分比
	DefaultDefendUnitID      int32 = 11             //静态守军默认步兵兵种配置 ID
	DefaultDefendUnitClass   int32 = 1              //静态守军默认步兵兵种类别
	DefaultDefendTroops      int32 = 600            //静态守军兜底守兵数量
	DefaultDefendAttackRange int32 = 150            //静态守军默认普攻射程（1.5 格，放大 100 倍）
	DefaultDefendMinAttr     int32 = 90             //静态守军攻防属性兜底下限
	DefaultDefendUnitHP      int64 = 120            //静态守军单兵基础生命值
	DefaultMonsterRewardExp  int32 = 180            //击败野怪兜底英雄经验奖励

	// 攻城掠夺基础资源道具 ID 与单次掠夺上限
	ResourceItemFood  int32 = 1001  //粮食资源道具 ID
	ResourceItemWood  int32 = 1002  //木材资源道具 ID
	ResourceItemStone int32 = 1003  //石料资源道具 ID
	ResourceItemGold  int32 = 1004  //金币资源道具 ID
	SiegeLootFood     int64 = 15000 //单次攻城胜利最大掠夺粮食量
	SiegeLootWood     int64 = 15000 //单次攻城胜利最大掠夺木材量
	SiegeLootStone    int64 = 8000  //单次攻城胜利最大掠夺石料量
	SiegeLootGold     int64 = 5000  //单次攻城胜利最大掠夺金币量

	// KvK 跨服常规归属服阵营编号
	KvkHomeSectorNorthWest int32 = 1 //1 服归属 KvK 西侧外环安全区
	KvkHomeSectorEast      int32 = 2 //2 服归属 KvK 东侧外环安全区
	KvkHomeSectorNorth     int32 = 3 //3 服归属 KvK 北侧外环安全区
	KvkHomeSectorSouth     int32 = 4 //4 服归属 KvK 南侧外环安全区
)

/*
功能: IsCityObjType 判断实体类型是否为玩家主城
*/
func IsCityObjType(objType int32) bool {
	return clientpb.SlgMapObjType(objType) == clientpb.SlgMapObjType_SLG_MAP_OBJ_CITY
}

/*
功能: IsResourceNodeObjType 判断实体类型是否为野外资源采集矿点（农田/林场/石矿/金矿）
*/
func IsResourceNodeObjType(objType int32) bool {
	switch clientpb.SlgMapObjType(objType) {
	case clientpb.SlgMapObjType_SLG_MAP_OBJ_FARM_NODE,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_WOOD_NODE,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_STONE_NODE,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_GOLD_NODE:
		return true
	default:
		return false
	}
}

/*
功能: IsMonsterObjType 判断实体类型是否为野外蛮族或巨龙 Boss
*/
func IsMonsterObjType(objType int32) bool {
	switch clientpb.SlgMapObjType(objType) {
	case clientpb.SlgMapObjType_SLG_MAP_OBJ_MONSTER,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_ELITE_BOSS:
		return true
	default:
		return false
	}
}

/*
功能: IsDiscoveryObjType 判断实体类型是否为远古遗迹探索点
*/
func IsDiscoveryObjType(objType int32) bool {
	return clientpb.SlgMapObjType(objType) == clientpb.SlgMapObjType_SLG_MAP_OBJ_DISCOVERY
}

/*
功能: IsWildSpawnObjType 判断实体类型是否属于生态区自动补刷的野外对象（资源矿/野怪/Boss/探索遗迹）
*/
func IsWildSpawnObjType(objType int32) bool {
	return IsResourceNodeObjType(objType) || IsMonsterObjType(objType) || IsDiscoveryObjType(objType)
}

/*
功能: IsAllianceTerritoryObjType 判断实体类型是否为联盟领地建筑（旗帜/中心要塞）
*/
func IsAllianceTerritoryObjType(objType int32) bool {
	switch clientpb.SlgMapObjType(objType) {
	case clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FORT:
		return true
	default:
		return false
	}
}

/*
功能: IsStrategicLandmarkObjType 判断实体类型是否为固定战略奇观地标（关隘/圣坛/帝国王座）
*/
func IsStrategicLandmarkObjType(objType int32) bool {
	switch clientpb.SlgMapObjType(objType) {
	case clientpb.SlgMapObjType_SLG_MAP_OBJ_PASS_GATE,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_ALTAR,
		clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER:
		return true
	default:
		return false
	}
}

/*
功能: IsCapturableBuildingObjType 判断实体类型是否为可攻占归属的联盟建筑或战略据点
*/
func IsCapturableBuildingObjType(objType int32) bool {
	return IsAllianceTerritoryObjType(objType) || IsStrategicLandmarkObjType(objType)
}
