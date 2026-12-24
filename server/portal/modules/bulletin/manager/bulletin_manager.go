package manager

import (
	"sort"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/portal/modules/bulletin/model"
)

/*
Portal 公告查询管理器，负责从全局公告集合读取当前生效中的登录/滚屏公告
*/
type BulletinManager struct {
}

/*
功能: HandleGetActiveBulletins 按公告类型与可选区服 ID 返回当前逻辑时间生效中的公告列表
*/
func (bulletinManager *BulletinManager) HandleGetActiveBulletins(bulletinType int32, sectorID int32) *model.PublicBulletinsResponse {
	nowMs := clock.NowMillis()
	response := &model.PublicBulletinsResponse{
		ServerTimeMs: nowMs,
		Items:        []model.PublicBulletinItem{},
	}
	if mongo.Db.DbGmBulletin == nil {
		return response
	}

	// 1. 拉取未手动下线的公告文档
	schema := mongo.Schema[db.DbGmBulletin]()
	filters := []mongo.Filter[db.DbGmBulletin]{
		mongo.Eq(schema, &schema.Offline, false),
	}
	if bulletinType == 1 || bulletinType == 2 {
		filters = append(filters, mongo.Eq(schema, &schema.Type, bulletinType))
	}
	docs, err := mongo.Db.DbGmBulletin.FindMany(
		mongo.And(filters...),
		mongo.SortBy(mongo.Desc(schema, &schema.Weight), mongo.Desc(schema, &schema.BeginTime)),
		200,
	)
	if err != nil {
		return response
	}

	// 2. 过滤生效时间窗与区服范围并按权重与上线时间倒序返回
	items := make([]model.PublicBulletinItem, 0, len(docs))
	for _, doc := range docs {
		if nowMs < doc.BeginTime || nowMs >= doc.EndTime {
			continue
		}
		if sectorID > 0 && len(doc.SectorIDs) > 0 && !containsSectorID(doc.SectorIDs, sectorID) {
			continue
		}
		positions := doc.Position
		if positions == nil {
			positions = []int32{}
		}
		items = append(items, model.PublicBulletinItem{
			BulletinID: doc.BulletinID,
			Type:       doc.Type,
			Title:      doc.Title,
			Content:    doc.Content,
			Weight:     doc.Weight,
			BeginTime:  doc.BeginTime,
			EndTime:    doc.EndTime,
			Duration:   doc.Duration,
			Position:   positions,
		})
	}
	sort.Slice(items, func(leftIndex, rightIndex int) bool {
		if items[leftIndex].Weight != items[rightIndex].Weight {
			return items[leftIndex].Weight > items[rightIndex].Weight
		}
		return items[leftIndex].BeginTime > items[rightIndex].BeginTime
	})
	response.Items = items
	return response
}

/*
功能: containsSectorID 判断区服 ID 是否命中公告目标区服集合
*/
func containsSectorID(sectorIDs []int32, targetSectorID int32) bool {
	for _, sectorID := range sectorIDs {
		if sectorID == targetSectorID {
			return true
		}
	}
	return false
}
