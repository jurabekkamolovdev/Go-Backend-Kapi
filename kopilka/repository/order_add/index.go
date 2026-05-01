package orderadd

import (
	"fmt"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type OrderAddRepository struct {
	db *gorm.DB
}

func NewOrderAddRepository(db *gorm.DB) interfaces.OrderAddRepositoryInterface {
	err := db.AutoMigrate(&models.Orders{})
	if err != nil {
		panic("Orderni migratsiyasida xatolik:")
	}
	return &OrderAddRepository{
		db: db,
	}
}

func (o *OrderAddRepository) GetCartByDeviceID(deviceID uuid.UUID) (*models.Carts, error) {
	var cart models.Carts
	if err := o.db.Where("device_id = ?", deviceID).First(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}

func (o *OrderAddRepository) GetCartItems(cartID uint) ([]*models.CartItems, error) {
	var cartItems []*models.CartItems
	if err := o.db.Select("*").Where("cart_id = ?", cartID).Find(&cartItems).Error; err != nil {
		return nil, err
	}
	return cartItems, nil
}

func (o *OrderAddRepository) OrderAdd(order *models.Orders) error {
	return o.db.Create(order).Error
}

func (o *OrderAddRepository) CreateOrders(orders []*models.OrderOperations) error {
	return o.db.Create(orders).Error
}

func (o *OrderAddRepository) GetUserByID(userID uint) (*models.User, error) {
	var user models.User
	if err := o.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (o *OrderAddRepository) GetAddressByID(addressID int64) (*models.Addresses, error) {
	var address models.Addresses
	if err := o.db.Where("id = ?", addressID).First(&address).Error; err != nil {
		return nil, err
	}
	return &address, nil
}

func (o *OrderAddRepository) GetItemsByID(id []uint) ([]*models.Items, error) {
	var item []*models.Items
	if err := o.db.Select("id").Where("id IN ?", id).Find(&item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (o *OrderAddRepository) UpdateOrderStatus(orderID uint, status string) error {
	// Обновляем только поле Status у заказа с указанным ID
	result := o.db.Model(&models.Orders{}).
		Where("id = ?", orderID).
		Update("status", status)

	if result.Error != nil {
		return result.Error
	}

	// Проверяем, обновилась ли запись
	if result.RowsAffected == 0 {
		return fmt.Errorf("order with ID %d not found", orderID)
	}

	return nil
}

func (o *OrderAddRepository) GetPaymentMethod(ID int64, userID uint) (*models.PaymentMethod, error) {
	var pMethod models.PaymentMethod
	if err := o.db.Select("*").Where("id = ? AND user_id = ?", ID, userID).First(&pMethod).Error; err != nil {
		return nil, err
	}
	return &pMethod, nil
}

func (o *OrderAddRepository) DeleteItemsFromCart(cart []*models.CartItems) error {
	var id []uint
	for _, val := range cart {
		id = append(id, val.ItemID)
	}
	if err := o.db.Where("item_id IN ?", id).Delete(&models.CartItems{}).Error; err != nil {
		return err
	}
	return nil
}