package orderoperationget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type OrderOperationGetRepository struct {
	db *gorm.DB
}

func NewOrderOperationGetRepository(db *gorm.DB) interfaces.OrderOperationGetRepositoryInterface {
	return &OrderOperationGetRepository{
		db: db,
	}
}

func (o *OrderOperationGetRepository) OrderOperationGet(orderID uint, limit, offset int) ([]*models.OrderOperations, error) {
	var orderOperaitons []*models.OrderOperations
	if err := o.db.Where("order_id = ?", orderID).Limit(limit).Offset(offset).Find(&orderOperaitons).Error; err != nil {
		return nil, err
	}
	return orderOperaitons, nil
}

func (o *OrderOperationGetRepository) Count() (int64, error) {
	var count int64
	if err := o.db.Model(&models.OrderOperations{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (o *OrderOperationGetRepository) CheckOrder(userID uint) (*models.Orders, error) {
	var orders models.Orders
	if err := o.db.Where("id = ?", userID).Find(&orders).Error; err != nil {
		return nil, err
	}
	return &orders, nil
}