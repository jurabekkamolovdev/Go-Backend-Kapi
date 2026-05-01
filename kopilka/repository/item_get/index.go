package itemget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type ItemGetRepository struct {
	db *gorm.DB
}

func NewItemGetRepository(db *gorm.DB) interfaces.ItemGetRepositoryInterface {
	err := db.AutoMigrate(&models.ItemGroups{})
	if err != nil {
		panic("ItemGroupni migratsiyasida xatolik:")
	}
	err = db.AutoMigrate(&models.Items{})
	if err != nil {
		panic("Itemni migratsiyasida xatolik:")
	}
	return &ItemGetRepository{
		db: db,
	}
}

func (i *ItemGetRepository) GetItems(limit, offset int) ([]*models.Items, error) {
	var items []*models.Items
	if err := i.db.Order("id ASC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (i *ItemGetRepository) Count() (int64, error) {
	var count int64
	if err := i.db.Model(&models.Items{}).Count(&count).Error; err != nil {
		return 0, nil
	}
	return count, nil
}

func (i *ItemGetRepository) GetItemByID(ID uint) ([]*models.Items, error) {
	var items []*models.Items
	if err := i.db.Where("id = ?", ID).First(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (i *ItemGetRepository) GetItemByGroupID(GroupID uint) ([]*models.Items, error) {
	var items []*models.Items
	if err := i.db.Where("group_id = ?", GroupID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (i *ItemGetRepository) GetItemByName(name string) ([]*models.Items, error) {
	var items []*models.Items
	searchPattern := "%" + name + "%"
	if err := i.db.Where("LOWER(name) LIKE LOWER(?) OR LOWER(name_ru) LIKE LOWER(?) OR LOWER(name_uz) LIKE LOWER(?) OR LOWER(name_en) LIKE LOWER(?)",
		searchPattern, searchPattern, searchPattern, searchPattern).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
