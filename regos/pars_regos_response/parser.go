package parser

import (
	"fmt"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/response/regos_response"
	"kapilka/regos/regos_api"
	"runtime"
	"sort"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Parser(store *gorm.DB) {
	ParserGroups(store)
	ParserItems(store)
}

func ParserItems(store *gorm.DB) {
    items, err := regos_api.ItemGet()
    if err != nil {
        _, file, line, _ := runtime.Caller(0)
        panic(fmt.Errorf("\n%s:%d\nParserItemsda xatolik: %v", file, line, err))
    }

    batchSize := 500 // или меньше, зависит от количества полей
    for i := 0; i < len(items.Result); i += batchSize {
        end := i + batchSize
        if end > len(items.Result) {
            end = len(items.Result)
        }

        batch := items.Result[i:end]
        var results []*models.Items
        for _, item := range batch {
            results = append(results, ConvertoItems(&item))
        }

        err := store.Clauses(clause.OnConflict{
            Columns:   []clause.Column{{Name: "id"}},
            UpdateAll: true,
        }).Create(&results).Error

        if err != nil {
            _, file, line, _ := runtime.Caller(0)
            panic(fmt.Errorf("\n%s:%d\nParserItemsda xatolik: %v", file, line, err))
        }
    }
}

func ParserGroups(store *gorm.DB) {
	groups, err := regos_api.ItemGroupsGet()
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		panic(fmt.Errorf("\n%s:%d\nParserGroupsda xatolik: %v", file, line, err))
	}

	// 1. Сортируем группы по родителям: сначала корни, потом дети
	sorted := sortGroupsByParentID(groups)

	// 2. Конвертация
	var results []*models.ItemGroups
	for _, g := range sorted {
		results = append(results, ConvertoGroups(&g))
	}

	// 3. Разбиваем на батчи
	const batchSize = 200

	for i := 0; i < len(results); i += batchSize {
		end := i + batchSize
		if end > len(results) {
			end = len(results)
		}

		batch := results[i:end]

		err := store.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			UpdateAll: true,
		}).Create(&batch).Error

		if err != nil {
			_, file, line, _ := runtime.Caller(0)
			panic(fmt.Errorf("\n%s:%d\nParserGroupsda xatolik: %v", file, line, err))
		}
	}
}

func sortGroupsByParentID(groups []regos_response.Group) []regos_response.Group {
	result := make([]regos_response.Group, len(groups))
	copy(result, groups)

	sort.Slice(result, func(i, j int) bool {
		// parent_id NULL → считаем как 0
		pi := result[i].ParentID
		pj := result[j].ParentID

		if pi == pj {
			return result[i].ID < result[j].ID
		}
		return pi < pj
	})

	return result
}

func ConvertoGroups(group *regos_response.Group) *models.ItemGroups {
	var parentID *uint
	if group.ParentID != 0 {
		tmp := uint(group.ParentID)
		parentID = &tmp
	}

	return &models.ItemGroups{
		ID:         uint(group.ID),
		Name:       group.Name,
		PathName:   group.Path,
		ParentID:   parentID,
		ChildCount: group.ChildCount,
	}
}

func ConvertoItems(item *regos_response.Item) *models.Items {
	return &models.Items{
		ID:              uint(item.ID),
		GroupID:         uint(item.Group.ID),     // Важно: item.Group.ID должен существовать в БД!
		SKU:             item.Code,               // SKU можно взять из Code (если это артикул/внутренний код)
		Articul:         item.Articul,
		Price:           0,                       // если нет цены — ставим 0 или позже добавим
		DiscountPrice:   0,
		DiscountPercent: 0,
		Name: 			 item.Name,	
		IMG:             item.ImageURL,
		Description:     item.Description,
		Unit:            item.Unit.Name,          	// если в Unit есть поле Name
		UnitType:        item.Unit.Type,   			// если нужно описание единицы измерения
		Stock:           float64(item.MinQuantity), // если это остаток или доступное количество
	}
}
