package cartget

import (
	"fmt"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartGetRepository struct {
	db *gorm.DB
}

func NewCartGetRepository(db *gorm.DB) interfaces.CartGetRepositoryInterface {
	err := db.AutoMigrate(&models.Carts{})
	if err != nil {
		panic(fmt.Errorf("cart initsializatsiyasida xatolik"))
	}
	return &CartGetRepository{
		db: db,
	}
}

func (c *CartGetRepository) InitCart(cart *models.Carts) error {
	if err := c.db.Create(cart).Error; err != nil {
		return err
	}
	return nil
}

func (c *CartGetRepository) CartGet(deviceID uuid.UUID) (*models.Carts, error) {
	var cart models.Carts
	if err := c.db.Where("device_id = ?", deviceID).First(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}