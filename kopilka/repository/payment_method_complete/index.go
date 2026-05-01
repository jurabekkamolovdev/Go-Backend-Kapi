package paymentmethodcomplete

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type PaymentMethodCompleteRepository struct {
	db *gorm.DB
}

func NewPaymentMethodCompleteRepository(db *gorm.DB) interfaces.PaymentMethodCompleteRepositoryInterface {
	return &PaymentMethodCompleteRepository{
		db: db,
	}
}

func (p *PaymentMethodCompleteRepository) GetToken(userID uint) (string, error) {
	var token models.PaymentMethod
	if err := p.db.Select("user_id, token").Where("user_id = ?", userID).Order("created_at DESC").First(&token).Error; err != nil {
		return "", err
	}
	return token.Token, nil
}

func (p *PaymentMethodCompleteRepository) GetData(userID uint) (*models.PaymentMethod, error) {
	var data models.PaymentMethod
	if err := p.db.Where("user_id = ?", userID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (p *PaymentMethodCompleteRepository) UpdateData(data *models.PaymentMethod) error {
	return p.db.Save(data).Error
}