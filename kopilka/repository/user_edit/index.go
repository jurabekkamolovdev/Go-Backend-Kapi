package useredit

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type UserEditRepository struct {
	db *gorm.DB
}

func NewUserEditRepository(db *gorm.DB) interfaces.UserEditRepositoryInterface {
	return &UserEditRepository{
		db: db,
	}
}

func (e *UserEditRepository) UserEdit(user *models.User) error {
	return e.db.Save(user).Error
}

func (e *UserEditRepository) GetUser(ID uint) (*models.User, error) {
	var user models.User
	if err := e.db.Where("id = ?", ID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}