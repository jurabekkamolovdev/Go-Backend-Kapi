package changephonecomplete

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type ChangePhoneRepository struct {
	db *gorm.DB
}

func NewChangePhoneCompleteRepository(db *gorm.DB) interfaces.ChangePhoneCompleteRepositoryInterface {
	return &ChangePhoneRepository{
		db: db,
	}
}

func (c *ChangePhoneRepository) GetAttempt(id uint) (*models.ChangePhoneAttempt, error) {
	var attempt models.ChangePhoneAttempt
	if err := c.db.Where("user_id = ?", id).First(&attempt).Error; err != nil {
		return nil, err
	}
	return &attempt, nil
}

func (c *ChangePhoneRepository) Complete(complete *models.ChangePhoneAttempt) error {
	if err := c.db.Model(complete).Update("complete_tries_count", complete.CompleteTriesCount+1).Error; err != nil {
		return err
	}
	return nil
}

func (c *ChangePhoneRepository) GetUser(id uint) (*models.User, error) {
	var user models.User
	if err := c.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *ChangePhoneRepository) SaveUser(user *models.User) error {
	if err := c.db.Save(user).Error; err != nil {
		return err
	}
	return nil
}