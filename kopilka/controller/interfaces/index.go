package interfaces

import Gin "github.com/gin-gonic/gin"

type DeviceControllerInterface interface {
	CreateDevice(context *Gin.Context)
}

type LoginAttemptInterface interface {
	CreateLginAttempt(context *Gin.Context)
}

type LoginCompleteControllerInterface interface {
	LoginComplete(context *Gin.Context)
}

type UserEditControllerInterface interface {
	UserEdit(context *Gin.Context)
}

type ChangePhoneAttemptControllerInterface interface {
	Change(context *Gin.Context)
}

type ChangePhoneCompleteInterface interface {
	Complete(context *Gin.Context)
}

type ItemGetControllerInterface interface {
	GetItems(context *Gin.Context)
}

type CartGetControllerInterface interface {
	CartGet(context *Gin.Context)
}

type CartItemAddInterface interface {
	CartItemAdd(context *Gin.Context)
}

type CartItemGetInterface interface {
	CartItemGet(context *Gin.Context)
}

type OrderAddInterface interface {
	OrderAdd(context *Gin.Context)
}

type OrderGetInerface interface {
	OrderGet(context *Gin.Context)
}

type OrderOperationGetInterface interface {
	OrderOperationGet(context *Gin.Context)
}

type WebHookControllerInterface interface {
	WebHook(context *Gin.Context)
}

type PaymentMethodAttemptControllerInterface interface {
	PaymentMethodAttempt(context *Gin.Context)
}

type PaymentMethodCompleteControllerInterface interface {
	PaymentMethod(context *Gin.Context)
}

type PaymentMethodGetControllerInterface interface {
	PaymentMethodGet(context *Gin.Context)
}

type TokenCheckControllerInterface interface {
	TokenCheck(context *Gin.Context)
}

type UserGetControllerInterface interface {
	UserGet(context *Gin.Context)
}

type ItemGroupGetControllerInterface interface {
	ItemGroupGet(context *Gin.Context)
}

type PaymentMethodDeleteControllerInterface interface {
	PaymentMethodDelete(context *Gin.Context)
}

type AddressAddControllerInterface interface {
	AddressAdd(context *Gin.Context)
}

type AddressGetControllerInterface interface {
	AddressGet(context *Gin.Context)
}

type AddressEditControllerInterface interface {
	AddressEdit(context *Gin.Context)
}