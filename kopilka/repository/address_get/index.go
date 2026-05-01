package addressget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type AddressGetRepository struct {
	db *gorm.DB
}

func NewAddressGetRepository(db *gorm.DB) interfaces.AddressGetRepositoryInterface {
	return &AddressGetRepository{
		db: db,
	}
}

func (a *AddressGetRepository) AddressGet(ID uint, offset, limit int64) ([]*models.Addresses, error) {
    var result []*models.Addresses
    if err := a.db.
        Where("user_id = ?", ID).
        Offset(int(offset)).
        Limit(int(limit)).
        Find(&result).Error; err != nil {
        return nil, err
    }

    return result, nil
}

func (a *AddressGetRepository) Count() (int64, error) {
	var count int64
	if err := a.db.Model(&models.Addresses{}).Count(&count).Error; err != nil {
		return 0, nil
	}
	return count, nil
}