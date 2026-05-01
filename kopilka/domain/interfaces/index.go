package interfaces

import (
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
)

type DevicesRepositoryInterface interface {
	Create(device *models.Devices) error
	Check(deviceID	*uuid.UUID) (*models.Devices, error)
}

type LoginAttemptRepositoryInterface interface {
	CreateLoginAttempt(loginAttempt *models.Attempt) (*models.Attempt, error)
	SaveLoginAttempt(loginAttempt *models.Attempt) error
}

type LoginCompleteRepositoryInterface interface {
	CreateUser(user *models.User) error
	CheckAttempt(phone string) (*models.Attempt, error)
	SaveTry(attempt *models.Attempt) error
	SaveUser(user *models.User) error
}

type UserEditRepositoryInterface interface {
	UserEdit(useredit *models.User) error
	GetUser(ID uint) (*models.User, error)
}

type ChangePhoneAttemptRepository interface {
	Change(change *models.ChangePhoneAttempt) error
}

type ChangePhoneCompleteRepositoryInterface interface {
	GetAttempt(id uint) (*models.ChangePhoneAttempt, error)
	Complete(complete *models.ChangePhoneAttempt) error
	GetUser(id uint) (*models.User, error)
	SaveUser(user *models.User) error
}

type ItemGetRepositoryInterface interface {
	GetItems(limit, offset int) ([]*models.Items, error)
	Count() (int64, error)
	GetItemByID(ID uint) ([]*models.Items, error)
	GetItemByGroupID(GroupID uint) ([]*models.Items, error)
	GetItemByName(name string) ([]*models.Items, error)
}

type CartGetRepositoryInterface interface {
	InitCart(cart *models.Carts) error
	CartGet(deviceID uuid.UUID) (*models.Carts, error)
}

type CartItemAddRepositoryInterface interface {
	GetCart(deviceID uuid.UUID) (*models.Carts, error)
	Check(cartID uint, ItemID uint) (*models.CartItems, error)
	CartItemAdd(cartItem *models.CartItems) (*models.CartItems, error)
	GetItemByID(id uint) (*models.Items, error)
}

type CartItemGetRepositoryInterface interface {
	GetCart(deviceID uuid.UUID) (*models.Carts, error)
	CartItemGet(cartID uint) ([]*models.CartItems, error)
	GetItemsByID(id []uint) ([]*models.Items, error)
}

type OrderAddRepositoryInterface interface {
	GetCartByDeviceID(deviceID uuid.UUID) (*models.Carts, error)
	GetCartItems(cartID uint) ([]*models.CartItems, error)
	OrderAdd(order *models.Orders) error
	CreateOrders(order []*models.OrderOperations) error
	GetUserByID(userID uint) (*models.User, error)
	GetAddressByID(addressID int64) (*models.Addresses, error)
	GetItemsByID(id []uint) ([]*models.Items, error)
	UpdateOrderStatus(orderID uint, status string) error
	GetPaymentMethod(ID int64, userID uint) (*models.PaymentMethod, error)
	DeleteItemsFromCart(cart []*models.CartItems) error
}

type OrderGetRepositoryInterface interface {
	OrderGet(userID uint, limit, offset int) ([]*models.Orders, error)
	Count() (int64, error)
}

type OrderOperationGetRepositoryInterface interface {
	CheckOrder(userID uint) (*models.Orders, error)
	OrderOperationGet(orderID uint, limit, offset int) ([]*models.OrderOperations, error)
	Count() (int64, error)
}

type WebHookRepositoryInterface interface {
	GetItemByID(id []uint) (*models.Items, error)
	SaveItem(item *models.Items) error
	DeleteItem(itemID []uint) error
}

type PaymentMethodAttemptRepositoryInterface interface {
	PaymentMethodCardCreate(card *models.PaymentMethod) error
	GetLastAttempt(userID uint) (*models.PaymentMethod, error)
	UpdateWaitData(pm *models.PaymentMethod) error
	UpdatePaymentMethod(save *models.PaymentMethod) error
}

type PaymentMethodCompleteRepositoryInterface interface {
	GetData(userID uint) (*models.PaymentMethod, error)
	UpdateData(data *models.PaymentMethod) error
	GetToken(userID uint) (string, error)
}

type PaymentMethodGetRepositoryInterface interface {
	PaymentMethodGet(ID uint) (*models.PaymentMethod, error)
}

type TokenCheckRepositoryInterface interface {
	TokenCheck(ID uint, deviceID uuid.UUID) error
}

type UserGetRepositoryInterface interface {
	UserGet(ID uint) (*models.User, error)
}

type ItemGroupGetRepositoryInterface interface {
	ItemGroupGet() ([]*models.ItemGroups, error)
	Count() (int64, error)
}

type PaymentMethodDeleteRepositoryInterface interface {
	PaymentMethodDelete(ID uint) error
}

type AddressAddRepositoryInterface interface {
	AddressAdd(save *models.Addresses) error
}

type AddressGetRepositoryInterface interface {
	AddressGet(ID uint, offset, limit int64) ([]*models.Addresses, error)
	Count() (int64, error)
}

type AddressEditRepositoryInterface interface {
	GetAddressesByUserID(id uint) ([]*models.Addresses, error)
	AddressEdit(save *models.Addresses) (*models.Addresses, error)
}