package cartitemadd

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartItemAddRepository struct {
	db *gorm.DB
}

func NewCartItemAddRepository(db *gorm.DB) interfaces.CartItemAddRepositoryInterface {
	err := db.AutoMigrate(&models.Carts{})
	if err != nil {
		panic("Cartni migratsiyasida xatolik")
	}
	return &CartItemAddRepository{
		db: db,
	}
}

func (c *CartItemAddRepository) GetCart(deviceID uuid.UUID) (*models.Carts, error) {
	var cart models.Carts
	if err := c.db.Where("device_id = ?", deviceID).First(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}

func (c *CartItemAddRepository) Check(cartID uint, ItemID uint) (*models.CartItems, error) {
	var cartItem models.CartItems
	if err := c.db.Where("cart_id = ? AND item_id = ?", cartID, ItemID).First(&cartItem).Error; err != nil {
		return nil, err
	}
	return &cartItem, nil
}

func (c *CartItemAddRepository) CartItemAdd(cartItem *models.CartItems) (*models.CartItems, error) {
	if err := c.db.Create(cartItem).Error; err != nil {
		return nil, err
	}
	return cartItem, nil
}

func (c *CartItemAddRepository) GetItemByID(id uint) (*models.Items, error) {
	var item models.Items
	if err := c.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}