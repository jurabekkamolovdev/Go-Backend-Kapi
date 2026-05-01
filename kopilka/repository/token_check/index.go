package tokencheck

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TokenCheckRepository struct {
	db *gorm.DB
}

func NewTokenCheckRepository(db *gorm.DB) interfaces.TokenCheckRepositoryInterface {
	return &TokenCheckRepository{
		db: db,
	}
}

func (t *TokenCheckRepository) TokenCheck(ID uint, deviceID uuid.UUID) error {
	if err := t.db.Where("id = ?", ID).First(&models.User{}).Error; err != nil {
		return err
	}
	if err := t.db.Where("device_id = ?", deviceID).First(&models.Devices{}).Error; err != nil {
		return err
	}
	return nil
}