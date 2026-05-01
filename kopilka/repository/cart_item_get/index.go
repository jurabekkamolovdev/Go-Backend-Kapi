package cartitemget

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartItemGetRepository struct {
	db *gorm.DB
}

func NewCartItemGetRepository(db *gorm.DB) interfaces.CartItemGetRepositoryInterface {
	return &CartItemGetRepository{
		db: db,
	}
}

func (c *CartItemGetRepository) GetCart(deviceID uuid.UUID) (*models.Carts, error) {
	var cart models.Carts
	if err := c.db.Where("device_id = ?", deviceID).First(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}

func (c *CartItemGetRepository) CartItemGet(cartID uint) ([]*models.CartItems, error) {
	var cartItem []*models.CartItems
	if err := c.db.Where("cart_id = ?", cartID).Find(&cartItem).Error; err != nil {
		return nil, err
	}
	return cartItem, nil
}

func (c *CartItemGetRepository) GetItemsByID(ids []uint) ([]*models.Items, error) {
	var items []*models.Items
	if err := c.db.Where("id IN ?", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}