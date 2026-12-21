package mongo

import (
	"bytes"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/db"
	accountsub "simplegoactor/server/common/db/subdoc/account"
	playersub "simplegoactor/server/common/db/subdoc/player"
	worldsub "simplegoactor/server/common/db/subdoc/world"
)

/*
功能: marshalWithExactRegistry 使用项目自定义 ExactNameStructCodec Registry 序列化文档为 BSON 字节流
*/
func marshalWithExactRegistry(t *testing.T, value any) []byte {
	t.Helper()
	var buf bytes.Buffer
	valueWriter := bson.NewDocumentWriter(&buf)
	encoder := bson.NewEncoder(valueWriter)
	encoder.SetRegistry(NewBSONRegistry())
	if err := encoder.Encode(value); err != nil {
		t.Fatalf("encode %T failed: %v", value, err)
	}
	return buf.Bytes()
}

/*
功能: unmarshalWithExactRegistry 使用项目自定义 ExactNameStructCodec Registry 反序列化 BSON 字节流
*/
func unmarshalWithExactRegistry(t *testing.T, raw []byte, target any) {
	t.Helper()
	valueReader := bson.NewDocumentReader(bytes.NewReader(raw))
	decoder := bson.NewDecoder(valueReader)
	decoder.SetRegistry(NewBSONRegistry())
	if err := decoder.Decode(target); err != nil {
		t.Fatalf("decode %T failed: %v", target, err)
	}
}

/*
功能: TestExactNameStructCodecRoundTrip 验证数据库结构体及其子文档按 Go 原字段名（仅主键为 _id）编解码且可无损还原
*/
func TestExactNameStructCodecRoundTrip(t *testing.T) {
	// 1. 验证 DbAccount + 嵌套 []AccountRole 的 BSON 键名与往返还原
	sourceAccount := db.DbAccount{
		Account:        "alice",
		OnlineServerID: 2,
		OnlinePlayerID: 10001,
		LoginAt:        1700000000000,
		Players: []accountsub.AccountRole{
			{
				PlayerID:        10001,
				HomeSectorID:    1,
				CurrentServerID: 2,
				Nickname:        "Alice_1",
				CastleLevel:     12,
				Power:           88888,
			},
		},
		CreatedAt: 1699999000000,
		UpdatedAt: 1700000001000,
	}

	rawAccount := marshalWithExactRegistry(t, sourceAccount)

	var rawMap bson.M
	if err := bson.Unmarshal(rawAccount, &rawMap); err != nil {
		t.Fatalf("unmarshal raw bson.M failed: %v", err)
	}
	if rawMap["_id"] != "alice" {
		t.Fatalf("expected _id=alice, got %v", rawMap["_id"])
	}
	if rawMap["OnlineServerID"] != int32(2) {
		t.Fatalf("expected OnlineServerID=2, got %v", rawMap["OnlineServerID"])
	}
	if _, hasSnake := rawMap["online_server_id"]; hasSnake {
		t.Fatalf("unexpected snake_case key online_server_id in %+v", rawMap)
	}

	var decodedAccount db.DbAccount
	unmarshalWithExactRegistry(t, rawAccount, &decodedAccount)
	if !reflect.DeepEqual(sourceAccount, decodedAccount) {
		t.Fatalf("account round-trip mismatch:\ngot:  %+v\nwant: %+v", decodedAccount, sourceAccount)
	}

	// 2. 验证复杂嵌套结构体 DbPlayer（含子结构体、map、指针 value 与切片）与 DbSlgTroop（含 omitempty）往返一致
	sourcePlayer := db.DbPlayer{
		PlayerID:        10001,
		Account:         "alice",
		Nickname:        "Alice_1",
		HomeSectorID:    1,
		CurrentServerID: 1001,
		Items:           map[int32]int64{1001: 5000, 1002: 3000},
		SlgData: playersub.SlgPlayerData{
			Buildings: map[int32]int32{1: 10},
			Heroes: map[int32]*playersub.SlgHero{
				2001: {HeroID: 2001, Level: 25, Star: 3},
			},
			Queues: []playersub.SlgQueue{
				{QueueID: "q1", QueueType: 1, TargetID: 1, TargetLevel: 11},
			},
			WallHP: 950,
			Power:  123456,
		},
	}
	rawPlayer := marshalWithExactRegistry(t, sourcePlayer)
	var decodedPlayer db.DbPlayer
	unmarshalWithExactRegistry(t, rawPlayer, &decodedPlayer)
	if !reflect.DeepEqual(sourcePlayer, decodedPlayer) {
		t.Fatalf("player round-trip mismatch:\ngot:  %+v\nwant: %+v", decodedPlayer, sourcePlayer)
	}

	sourceTroop := db.DbSlgTroop{
		TroopID:       500001,
		OwnerPlayerID: 10001,
		Waypoints:     []worldsub.SlgTilePos{{X: 10, Y: 20}, {X: 15, Y: 25}},
		AttrSnapshot:  worldsub.SlgBattleAttrSnapshot{Atk: 120, Def: 90, HP: 500},
	}
	rawTroop := marshalWithExactRegistry(t, sourceTroop)
	var rawTroopMap bson.M
	if err := bson.Unmarshal(rawTroop, &rawTroopMap); err != nil {
		t.Fatalf("unmarshal raw troop bson.M failed: %v", err)
	}
	if _, exists := rawTroopMap["TradeResMap"]; exists {
		t.Fatalf("expected empty omitempty field TradeResMap to be omitted")
	}
	var decodedTroop db.DbSlgTroop
	unmarshalWithExactRegistry(t, rawTroop, &decodedTroop)
	if !reflect.DeepEqual(sourceTroop, decodedTroop) {
		t.Fatalf("troop round-trip mismatch:\ngot:  %+v\nwant: %+v", decodedTroop, sourceTroop)
	}
}

/*
功能: TestQueryBuilderDSL 验证基于结构体字段指针偏移的强类型查询、更新、数组路径与排序构造器
*/
func TestQueryBuilderDSL(t *testing.T) {
	dbAccount := Schema[db.DbAccount]()
	accountRole := Schema[accountsub.AccountRole]()
	dbMail := Schema[db.DbMail]()
	dbPlayer := Schema[db.DbPlayer]()

	// 1. 验证 And + EqElem 过滤条件
	filter := And(
		Eq(dbAccount, &dbAccount.Account, "alice"),
		EqElem(dbAccount, &dbAccount.Players, accountRole, &accountRole.PlayerID, int64(10001)),
	)
	wantFilter := bson.D{
		{Key: "_id", Value: "alice"},
		{Key: "Players.PlayerID", Value: int64(10001)},
	}
	if !reflect.DeepEqual(filter.Doc, wantFilter) {
		t.Fatalf("filter mismatch: got %+v, want %+v", filter.Doc, wantFilter)
	}

	// 2. 验证 Set + AssignPos 更新语句
	update := Set(
		AssignPos(dbAccount, &dbAccount.Players, accountRole, &accountRole.CurrentServerID, int32(1001)),
		Assign(dbAccount, &dbAccount.OnlineServerID, int32(1001)),
	)
	wantUpdate := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "Players.$.CurrentServerID", Value: int32(1001)},
			{Key: "OnlineServerID", Value: int32(1001)},
		}},
	}
	if !reflect.DeepEqual(update.Doc, wantUpdate) {
		t.Fatalf("update mismatch: got %+v, want %+v", update.Doc, wantUpdate)
	}

	// 3. 验证嵌套子结构体字段指针（如 &dbPlayer.SlgData.Power -> SlgData.Power）
	nestedFilter := Eq(dbPlayer, &dbPlayer.SlgData.Power, int64(99999))
	wantNested := bson.D{{Key: "SlgData.Power", Value: int64(99999)}}
	if !reflect.DeepEqual(nestedFilter.Doc, wantNested) {
		t.Fatalf("nested filter mismatch: got %+v, want %+v", nestedFilter.Doc, wantNested)
	}

	// 4. 验证同字段范围条件自动升级为 $and
	rangeFilter := And(
		Gte(dbMail, &dbMail.CreatedAt, int64(100)),
		Lte(dbMail, &dbMail.CreatedAt, int64(200)),
	)
	if len(rangeFilter.Doc) != 1 || rangeFilter.Doc[0].Key != "$and" {
		t.Fatalf("expected conflict range filter to wrap in $and, got %+v", rangeFilter.Doc)
	}

	// 5. 验证 SortBy 排序键
	sortSpec := SortBy(
		Asc(dbMail, &dbMail.ReceiverID),
		Desc(dbMail, &dbMail.CreatedAt),
	)
	wantSort := bson.D{
		{Key: "ReceiverID", Value: int32(1)},
		{Key: "CreatedAt", Value: int32(-1)},
	}
	if !reflect.DeepEqual(sortSpec.Doc, wantSort) {
		t.Fatalf("sort mismatch: got %+v, want %+v", sortSpec.Doc, wantSort)
	}
}
