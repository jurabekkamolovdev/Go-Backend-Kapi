package interfaces

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"

	"github.com/google/uuid"
)


type DevicesUseCaseIneterface interface {
	CreateDevice(device *kapilka_request.HomeRequest) error
}

type LoginAttemptUseCaseInterface interface {
	CreateLoginAttempt(loginAttempt *kapilka_request.Attempt) error
}

type LoginCompleteUseCaseInterface interface {
	LoginComplete(loginComplete *kapilka_request.Attempt) (*kapilka_response.User, error)
}

type UserEditUseCaseInterface interface {
	UserEdit(useredit *kapilka_request.Attempt, userID uint) (*kapilka_response.User, error)
}

type ChangePhoneAttemptUseCaseInterface interface {
	Change(change *kapilka_request.ChangePhoneAttempt, ID uint) error
}

type ChangePhoneCompleteUseCaseInterface interface {
	Complete(complete*kapilka_request.ChangePhoneAttempt, id uint) (*kapilka_response.User, error)
}

type ItemGetUseCaseInterface interface {
	GetItemByID(ID uint) ([]*kapilka_response.Items, int64, error)
	GetItemByGroupID(GroupID uint) ([]*kapilka_response.Items, int64, error)
	GetItemByName(name string) ([]*kapilka_response.Items, int64, error)
	GetItem(req *kapilka_request.ItemGetRequest) ([]*kapilka_response.Items, int64, error)
}

type CartGetUseCaseInterface interface {
	CartGet(deviceID uuid.UUID) (*kapilka_response.Carts, error)
}

type CartItemAddUseCaseInterface interface {
	CartItemAdd(cartItem *kapilka_request.CartItemAddRequest, deviceID uuid.UUID) (*kapilka_response.CartItems, error)
}

type CartItemGetUseCaseInterface interface {
	CartItemGet(deviceID uuid.UUID) ([]*kapilka_response.CartItems, error)
}

type OrderAddUseCaseInterface interface {
	OrderAdd(deviceID uuid.UUID, userID uint, req *kapilka_request.OrderAddRequest) (*kapilka_response.Orders, error)
}

type OrderGetUseCaseInterface interface {
	OrderGet(req *kapilka_request.OrderGetRequest, userID uint) ([]*kapilka_response.Orders, int64, error)
}

type OrderOperationGetUseCaseInterface interface {
	OrderOperationGet(req *kapilka_request.OrderOperationsRequest, userID uint) ([]*kapilka_response.OrderOperations, int64, error)
}

type WebHookUseCaseInterface interface {
	WebHookUseCase(webhook *kapilka_request.WebHook) error
}

type PaymentMethodAttemptUseCaseInterface interface {
	PaymentMethodAttempt(req *kapilka_request.PaymentMethodRequest, userID uint) (*kapilka_response.PaymentMethodResponse, bool)
}

type PaymentMethodCompleteUseCaseInterface interface {
	PaymentMethod(req *kapilka_request.PaymentMethodRequest, userID uint) bool
}

type PaymentMethodGetUseCaseInterface interface {
	PaymentMethodGet(ID uint) (*kapilka_response.PaymentMethod, error)
}

type TokenCheckUseCaseInterface interface {
	TokenCheck(ID uint, deviceID uuid.UUID) error
}

type UserGetUseCaseInterface interface {
	UserGet(ID uint) (*kapilka_response.RUser, error)
}

type ItemGroupGetUseCaseInterface interface {
	ItemGroupGet() ([]*kapilka_response.ItemGroups, int64, error)
}

type PaymentMethodDeleteUseCaseInterface interface {
	PaymentMethodDelete(ID uint) error
}

type AddressAddUseCaseInterface interface {
	AddressAdd(ID uint, req *kapilka_request.DeliveryAddress) (*kapilka_response.DeliveryAddress, error)
}

type AddressGetUseCaseInterface interface {
	AddressGet(ID uint, req *kapilka_request.DeliveryAddressGet) ([]*kapilka_response.DeliveryAddress, int64, error)
}

type AddressEditUseCaseInterface interface {
	AddressEdit(id uint, req *kapilka_request.DeliveryAddressEdit) (*kapilka_response.DeliveryAddress, error)
}