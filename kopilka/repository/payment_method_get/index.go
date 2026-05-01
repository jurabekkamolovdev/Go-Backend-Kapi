package paymentmethodget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type PaymentMethodGetRepository struct {
	db *gorm.DB
}

func NewPaymentMethodGetRepository(db *gorm.DB) interfaces.PaymentMethodGetRepositoryInterface {
	return &PaymentMethodGetRepository{
		db: db,
	}
}

func (p *PaymentMethodGetRepository) PaymentMethodGet(ID uint) (*models.PaymentMethod, error) {
	var pm models.PaymentMethod
	if err := p.db.Where("user_id = ?", ID).First(&pm).Error; err != nil {
		return nil, err
	}
	return &pm, nil
}