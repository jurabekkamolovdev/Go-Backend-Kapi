package addressedit

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type AddressEditRepository struct {
	db *gorm.DB
}

func NewAddressEditRepository(db *gorm.DB) interfaces.AddressEditRepositoryInterface {
	return &AddressEditRepository{
		db: db,
	}
}

func (a *AddressEditRepository) GetAddressesByUserID(id uint) ([]*models.Addresses, error) {
	var addresses []*models.Addresses
	if err := a.db.Where("user_id = ?", id).Find(&addresses).Error; err != nil {
		return nil, err
	}
	return addresses, nil
}

func (a *AddressEditRepository) AddressEdit(address *models.Addresses) (*models.Addresses, error) {
	if err := a.db.Save(address).Error; err != nil {
		return nil, err
	}
	return address, nil
}