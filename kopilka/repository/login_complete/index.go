package logincomplete

import (
	"fmt"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type LoginCompleteRepository struct {
	db *gorm.DB
}

func NewLoginCompleteRepository(db *gorm.DB) interfaces.LoginCompleteRepositoryInterface {
	err := db.AutoMigrate(&models.User{})
	if err != nil {
		panic(fmt.Errorf("\nUserni auto migratsiyasida xatolik: %v", err))
	}
	return &LoginCompleteRepository{
		db: db,
	}
}

func (l *LoginCompleteRepository) CreateUser(user *models.User) error {
	if err := l.db.Create(user).Error; err != nil {
		return err
	}
	return nil
}

func (l *LoginCompleteRepository) CheckAttempt(phone string) (*models.Attempt, error) {
	var resp models.Attempt
	if err := l.db.Where("phone = ?", phone).First(&resp).Error; err != nil {
		return nil, err
	}
	return &resp, nil
}

func (l *LoginCompleteRepository) SaveTry(attempt *models.Attempt) error {
	if err := l.db.Model(attempt).Update("complete_tries_count", attempt.CompleteTriesCount+1); err != nil {
		return err.Error
	}
	return nil
}

func (l *LoginCompleteRepository) SaveUser(user *models.User) error {
	if err := l.db.Save(user).Error; err != nil {
		return err
	}
	return nil
}