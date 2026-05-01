package loginattempt

import (
	"fmt"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"runtime"

	"gorm.io/gorm"
)

type LoginRepository struct {
	db *gorm.DB
}

func NewLoginRepository(db *gorm.DB) interfaces.LoginAttemptRepositoryInterface {
	err := db.AutoMigrate(&models.Attempt{})
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		panic(fmt.Errorf("\n%s:%d\nAttemptni migratsiyasida xatolik: %v", file, line, err))
	}
	return &LoginRepository{
		db: db,
	}
}

func (l *LoginRepository) CreateLoginAttempt(loginAttempt *models.Attempt) (*models.Attempt, error) {
	if err := l.db.Create(loginAttempt).Error; err != nil {
		return nil, err
	}
	return loginAttempt, nil
}

func (l *LoginRepository) SaveLoginAttempt(loginAttempt *models.Attempt) error {
	return l.db.Save(loginAttempt).Error
}