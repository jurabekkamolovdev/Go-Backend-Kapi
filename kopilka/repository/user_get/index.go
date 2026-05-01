package userget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type UserGetRepository struct {
	db *gorm.DB
}

func NewUserGetRepository(db *gorm.DB) interfaces.UserGetRepositoryInterface {
	return &UserGetRepository{
		db: db,
	}
}

func (u *UserGetRepository) UserGet(ID uint) (*models.User, error) {
	var user models.User
	if err := u.db.Where("id = ?", ID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}