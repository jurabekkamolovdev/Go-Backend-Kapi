package itemgroupget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type ItemGroupsRepository struct {
	db *gorm.DB
}

func NewItemGroupsRepository(db *gorm.DB) interfaces.ItemGroupGetRepositoryInterface {
	return &ItemGroupsRepository{
		db: db,
	}
}

func (i *ItemGroupsRepository) ItemGroupGet() ([]*models.ItemGroups, error) {
	var groups []*models.ItemGroups
	if err := i.db.Order("id ASC, parent_id ASC").Find(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}

func (i *ItemGroupsRepository) Count() (int64, error) {
	var count int64
	if err := i.db.Model(&models.ItemGroups{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}