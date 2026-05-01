package paymentmethoddelete

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type PaymentMethodDeleteRepository struct {
	db *gorm.DB
}

func NewPaymentMethodDeleteRepository(db *gorm.DB) interfaces.PaymentMethodDeleteRepositoryInterface {
	return &PaymentMethodDeleteRepository{
		db: db,
	}
}

func (p *PaymentMethodDeleteRepository) PaymentMethodDelete(ID uint) error {
	return p.db.Where("user_id = ?", ID).Delete(&models.PaymentMethod{}).Error
}