package addressadd

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type AddressAddRepository struct {
	db *gorm.DB
}

func NewAddressAddRepository(db *gorm.DB) interfaces.AddressAddRepositoryInterface {
	err := db.AutoMigrate(&models.Addresses{})
	if err != nil {
		panic("Orderni migratsiyasida xatolik:")
	}
	return &AddressAddRepository{
		db: db,
	}
}

func (a *AddressAddRepository) AddressAdd(save *models.Addresses) error {
	return a.db.Create(save).Error
}