package db

/*
DbSlgMapObj 强类型查询与更新字段集合
*/
type DbSlgMapObjFields struct {
	ObjID                 Field[DbSlgMapObj, int64]  //大地图静态实体唯一 ID（主键 _id）
	ObjType               Field[DbSlgMapObj, int32]  //大地图静态实体类型
	ConfigID              Field[DbSlgMapObj, int32]  //策划表配置 ID
	RegionX               Field[DbSlgMapObj, int32]  //所在 Region 网格 X 坐标
	RegionY               Field[DbSlgMapObj, int32]  //所在 Region 网格 Y 坐标
	X                     Field[DbSlgMapObj, int32]  //大地图瓦片 X 坐标
	Y                     Field[DbSlgMapObj, int32]  //大地图瓦片 Y 坐标
	Footprint             Field[DbSlgMapObj, int32]  //占地边长格数
	Level                 Field[DbSlgMapObj, int32]  //当前等级
	Name                  Field[DbSlgMapObj, string] //实体名称
	OwnerPlayerID         Field[DbSlgMapObj, int64]  //归属玩家唯一 ID
	OwnerName             Field[DbSlgMapObj, string] //归属玩家昵称
	AllianceID            Field[DbSlgMapObj, int64]  //归属联盟唯一 ID
	AllianceTag           Field[DbSlgMapObj, string] //归属联盟简称标签
	AllianceName          Field[DbSlgMapObj, string] //归属联盟名称
	HomeSectorID          Field[DbSlgMapObj, int32]  //玩家归属常驻区服 ID
	ShieldEndMs           Field[DbSlgMapObj, int64]  //主城和平护盾结束时间戳（毫秒）
	WallHP                Field[DbSlgMapObj, int32]  //城墙当前剩余耐久度
	MaxWallHP             Field[DbSlgMapObj, int32]  //城墙最大耐久度上限
	BurnEndMs             Field[DbSlgMapObj, int64]  //城墙着火燃烧结束时间戳（毫秒）
	CrossShadow           Field[DbSlgMapObj, bool]   //是否处于跨服出战虚影状态
	RemainResource        Field[DbSlgMapObj, int64]  //资源矿点当前剩余储量
	TotalResource         Field[DbSlgMapObj, int64]  //资源矿点初始总储量
	ResourceItemID        Field[DbSlgMapObj, int32]  //资源矿点对应道具 ID
	BaseGatherRatePerMin  Field[DbSlgMapObj, int32]  //每分钟基础采集速率
	MonsterTroops         Field[DbSlgMapObj, int32]  //野怪当前剩余兵力
	MonsterMaxTroops      Field[DbSlgMapObj, int32]  //野怪初始最大兵力
	MonsterAtk            Field[DbSlgMapObj, int32]  //野怪基础攻击力
	MonsterDef            Field[DbSlgMapObj, int32]  //野怪基础防御力
	BuildProgressPermille Field[DbSlgMapObj, int32]  //联盟建筑建造进度千分比
	Power                 Field[DbSlgMapObj, int64]  //综合战力数值
	OccupyStartMs         Field[DbSlgMapObj, int64]  //战略建筑开始占领时间戳（毫秒）
	UpdatedAt             Field[DbSlgMapObj, int64]  //记录最近更新时间戳（毫秒）
}

// DbSlgMapObjField DbSlgMapObj 强类型字段单例
var DbSlgMapObjField = DbSlgMapObjFields{
	ObjID:                 Field[DbSlgMapObj, int64]{Name: "_id"},
	ObjType:               Field[DbSlgMapObj, int32]{Name: "ObjType"},
	ConfigID:              Field[DbSlgMapObj, int32]{Name: "ConfigID"},
	RegionX:               Field[DbSlgMapObj, int32]{Name: "RegionX"},
	RegionY:               Field[DbSlgMapObj, int32]{Name: "RegionY"},
	X:                     Field[DbSlgMapObj, int32]{Name: "X"},
	Y:                     Field[DbSlgMapObj, int32]{Name: "Y"},
	Footprint:             Field[DbSlgMapObj, int32]{Name: "Footprint"},
	Level:                 Field[DbSlgMapObj, int32]{Name: "Level"},
	Name:                  Field[DbSlgMapObj, string]{Name: "Name"},
	OwnerPlayerID:         Field[DbSlgMapObj, int64]{Name: "OwnerPlayerID"},
	OwnerName:             Field[DbSlgMapObj, string]{Name: "OwnerName"},
	AllianceID:            Field[DbSlgMapObj, int64]{Name: "AllianceID"},
	AllianceTag:           Field[DbSlgMapObj, string]{Name: "AllianceTag"},
	AllianceName:          Field[DbSlgMapObj, string]{Name: "AllianceName"},
	HomeSectorID:          Field[DbSlgMapObj, int32]{Name: "HomeSectorID"},
	ShieldEndMs:           Field[DbSlgMapObj, int64]{Name: "ShieldEndMs"},
	WallHP:                Field[DbSlgMapObj, int32]{Name: "WallHP"},
	MaxWallHP:             Field[DbSlgMapObj, int32]{Name: "MaxWallHP"},
	BurnEndMs:             Field[DbSlgMapObj, int64]{Name: "BurnEndMs"},
	CrossShadow:           Field[DbSlgMapObj, bool]{Name: "CrossShadow"},
	RemainResource:        Field[DbSlgMapObj, int64]{Name: "RemainResource"},
	TotalResource:         Field[DbSlgMapObj, int64]{Name: "TotalResource"},
	ResourceItemID:        Field[DbSlgMapObj, int32]{Name: "ResourceItemID"},
	BaseGatherRatePerMin:  Field[DbSlgMapObj, int32]{Name: "BaseGatherRatePerMin"},
	MonsterTroops:         Field[DbSlgMapObj, int32]{Name: "MonsterTroops"},
	MonsterMaxTroops:      Field[DbSlgMapObj, int32]{Name: "MonsterMaxTroops"},
	MonsterAtk:            Field[DbSlgMapObj, int32]{Name: "MonsterAtk"},
	MonsterDef:            Field[DbSlgMapObj, int32]{Name: "MonsterDef"},
	BuildProgressPermille: Field[DbSlgMapObj, int32]{Name: "BuildProgressPermille"},
	Power:                 Field[DbSlgMapObj, int64]{Name: "Power"},
	OccupyStartMs:         Field[DbSlgMapObj, int64]{Name: "OccupyStartMs"},
	UpdatedAt:             Field[DbSlgMapObj, int64]{Name: "UpdatedAt"},
}
