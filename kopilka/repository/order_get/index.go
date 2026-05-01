package orderget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type OrderGetRepository struct {
	db *gorm.DB
}

func NewOrderGetRepository(db *gorm.DB) interfaces.OrderGetRepositoryInterface {
	return &OrderGetRepository{
		db: db,
	}
}

func (o *OrderGetRepository) OrderGet(userID uint, limit, offset int) ([]*models.Orders, error) {
	var orders []*models.Orders
	if err := o.db.Where("user_id = ?", userID).Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (o *OrderGetRepository) Count() (int64, error) {
	var count int64
	if err := o.db.Model(&models.Orders{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}