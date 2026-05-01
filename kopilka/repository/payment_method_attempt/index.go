package paymentmethodattempt

import (
	"fmt"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type PaymentMethodAttemptRepository struct {
	db *gorm.DB
}

func NewPaymentMethodAttemptRepository(db *gorm.DB) interfaces.PaymentMethodAttemptRepositoryInterface {
	err := db.AutoMigrate(&models.PaymentMethod{})
	if err != nil {
		panic(fmt.Errorf("error init payme models"))
	}
	return &PaymentMethodAttemptRepository{
		db: db,
	}
}

func (p *PaymentMethodAttemptRepository) PaymentMethodCardCreate(card *models.PaymentMethod) error {
	return p.db.Create(card).Error
}

func (p *PaymentMethodAttemptRepository) UpdatePaymentMethod(save *models.PaymentMethod) error {
	return p.db.Save(save).Error
}

func (r *PaymentMethodAttemptRepository) GetLastAttempt(userID uint) (*models.PaymentMethod, error) {
    var pm models.PaymentMethod

    err := r.db.Select("user_id").
        Where("user_id = ?", userID).
        Order("last_sent DESC").
        First(&pm).
        Error

    if err != nil {
        return nil, err
    }

    return &pm, nil
}

func (r *PaymentMethodAttemptRepository) UpdateWaitData(pm *models.PaymentMethod) error {
    return r.db.
        Model(&models.PaymentMethod{}).
        Where("id = ?", pm.ID).
        Updates(map[string]interface{}{
            "wait":      pm.Wait,
            "last_sent": pm.LastSent,
        }).Error
}

