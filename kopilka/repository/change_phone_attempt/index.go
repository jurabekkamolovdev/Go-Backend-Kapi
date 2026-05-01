package changephoneattempt

import (
	"fmt"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type ChangeRepository struct {
	db *gorm.DB
}

func NewChangeRepository(db *gorm.DB) interfaces.ChangePhoneAttemptRepository {
	err := db.AutoMigrate(&models.ChangePhoneAttempt{})
	if err != nil {
		panic(fmt.Errorf("\nChange Phone modelini migratsiyasida xatolik: %v", err))
	}
	return &ChangeRepository{
		db: db,
	}
}

func (c *ChangeRepository) Change(change *models.ChangePhoneAttempt) error {
	return c.db.Create(change).Error
}