package dependencies

import (
	AddressAdd "kapilka/kopilka/controller/address_add"
	AddressEdit "kapilka/kopilka/controller/address_edit"
	AddressGet "kapilka/kopilka/controller/address_get"
	CartGetCont "kapilka/kopilka/controller/cart_get"
	CartItemAddController "kapilka/kopilka/controller/cart_item_add"
	CartItemGetController "kapilka/kopilka/controller/cart_item_get"
	ChangePhoneController "kapilka/kopilka/controller/change_phone_attempt"
	CompleteController "kapilka/kopilka/controller/change_phone_complete"
	DevicesController "kapilka/kopilka/controller/devices"
	ItemGet "kapilka/kopilka/controller/item_get"
	ItemGroupGet "kapilka/kopilka/controller/item_group_get"
	LoginController "kapilka/kopilka/controller/login_attempt"
	LoginCompleteControllers "kapilka/kopilka/controller/login_complete"
	OrderAddController "kapilka/kopilka/controller/order_add"
	OrderGetController "kapilka/kopilka/controller/order_get"
	OrderOperationGetConroller "kapilka/kopilka/controller/order_operation_get"
	PaymentMethodAttemptController "kapilka/kopilka/controller/payment_method_attempt"
	PaymentMethodController "kapilka/kopilka/controller/payment_method_complete"
	PaymentMethodDelete "kapilka/kopilka/controller/payment_method_delete"
	PaymentMethodGet "kapilka/kopilka/controller/payment_method_get"
	TokenCheck "kapilka/kopilka/controller/token_check"
	usereditController "kapilka/kopilka/controller/user_edit"
	UserGet "kapilka/kopilka/controller/user_get"
	WebHookController "kapilka/kopilka/controller/web_hook"
	AddressAddRepository "kapilka/kopilka/repository/address_add"
	AddressEditRepository "kapilka/kopilka/repository/address_edit"
	AddressGetRepository "kapilka/kopilka/repository/address_get"
	CartGetRepository "kapilka/kopilka/repository/cart_get"
	CartItemAddRepository "kapilka/kopilka/repository/cart_item_add"
	CartItemGetRepository "kapilka/kopilka/repository/cart_item_get"
	ChangeRepository "kapilka/kopilka/repository/change_phone_attempt"
	ChangePhoneCompleterepository "kapilka/kopilka/repository/change_phone_complete"
	DevicesRepository "kapilka/kopilka/repository/devices"
	ItemGetRepository "kapilka/kopilka/repository/item_get"
	ItemGroupRepository "kapilka/kopilka/repository/item_group_get"
	LoginRepository "kapilka/kopilka/repository/login_attempt"
	CompleteRepository "kapilka/kopilka/repository/login_complete"
	OrderAddRepository "kapilka/kopilka/repository/order_add"
	OrderOperationrepository "kapilka/kopilka/repository/order_get"
	OrderOperationGetRepository "kapilka/kopilka/repository/order_operation_get"
	PaymentMethodAttemptRepository "kapilka/kopilka/repository/payment_method_attempt"
	PaymentMethodCompleteRepository "kapilka/kopilka/repository/payment_method_complete"
	PaymentMethodDeleteRepository "kapilka/kopilka/repository/payment_method_delete"
	PaymentMethodGetRepository "kapilka/kopilka/repository/payment_method_get"
	TokenCheckRepository "kapilka/kopilka/repository/token_check"
	usereditRepository "kapilka/kopilka/repository/user_edit"
	UserGetRepository "kapilka/kopilka/repository/user_get"
	WebHookRepository "kapilka/kopilka/repository/web_hook"
	addressadd "kapilka/kopilka/usecase/address_add"
	addressedit "kapilka/kopilka/usecase/address_edit"
	addressget "kapilka/kopilka/usecase/address_get"
	cartget "kapilka/kopilka/usecase/cart_get"
	cartitemadd "kapilka/kopilka/usecase/cart_item_add"
	cartitemget "kapilka/kopilka/usecase/cart_item_get"
	changephoneattempt "kapilka/kopilka/usecase/change_phone_attempt"
	changephonecomplete "kapilka/kopilka/usecase/change_phone_complete"
	DevicesUseCase "kapilka/kopilka/usecase/devices"
	itemget "kapilka/kopilka/usecase/item_get"
	itemgroupget "kapilka/kopilka/usecase/item_group_get"
	loginattempt "kapilka/kopilka/usecase/login_attempt"
	logincomplete "kapilka/kopilka/usecase/login_complete"
	orderadd "kapilka/kopilka/usecase/order_add"
	orderget "kapilka/kopilka/usecase/order_get"
	orderoperationget "kapilka/kopilka/usecase/order_operation_get"
	paymentmethodattempt "kapilka/kopilka/usecase/payment_method_attempt"
	paymentmethodcomplete "kapilka/kopilka/usecase/payment_method_complete"
	paymentmethoddelete "kapilka/kopilka/usecase/payment_method_delete"
	paymentmethodget "kapilka/kopilka/usecase/payment_method_get"
	tokencheck "kapilka/kopilka/usecase/token_check"
	useredit "kapilka/kopilka/usecase/user_edit"
	userget "kapilka/kopilka/usecase/user_get"
	webhook "kapilka/kopilka/usecase/web_hook"

	"gorm.io/gorm"
)

type Dependencies struct {
	// -- DEVICES
	DeviceController *DevicesController.DevicesController
	// DEVICES --
	// -- LOGINATTEMPT
	LoginAttempt *LoginController.LoginAttemptCotntroller
	// LOGINATTEMPT --
	// -- LOGINCOMPLETE
	LoginCompleteController *LoginCompleteControllers.LoginCompleteController
	// LOGINCOMPLETE --
	// -- USEREDIT
	UserEditController *usereditController.UserEditController
	// USEREDIT --
	// -- CHANGEPHONEATTEMPT
	ChangePhoneAttemptController *ChangePhoneController.ChangeController
	// CHANGEPHONEATTEMPT --
	// -- CHANGEPHONECOMPLETE
	ChangePhoneCompleteController *CompleteController.ChangePhoneCompleteController
	// CHANGEPHONECOMPLETE --
	// -- GETITEM
	ItemGetController *ItemGet.ItemGetController
	// GETITEM --
	// -- CARTGET
	CartController *CartGetCont.CartGetController
	// CARTGET --
	// -- CARTITEMADD
	CartItemAddController *CartItemAddController.CartItemAddController
	// CARTITEMADD --
	// -- CARTITEMGET
	CartItemGetController *CartItemGetController.CartItemGetController
	// CARTITEMGET --
	// -- ORDERADD
	OrderAddController *OrderAddController.OrderAddController
	// ORDERADD --
	// -- ORDERGET
	OrderGetController *OrderGetController.OrderGetController
	// ORDERGET --
	// -- ORDEROPERATIONGET
	OrderOperationGetController *OrderOperationGetConroller.OrderOperationGetController
	// ORDEROPERATIONGET --
	// -- WEBHOOK
	WebHookController *WebHookController.WebHookController
	// WEBHOOK --
	// -- PAYMENTMETHODADDATTEMPT
	PaymentMathodAddAttemptController *PaymentMethodAttemptController.PaymentMethodController
	// PAYMENTMETHODADDATTEMPT --
	// -- PAYMENTMETHODCOMPLETECONTROLLER
	PaymentMethodCompleteController *PaymentMethodController.PaymentMethodController
	// PAYMENTMETHODCOMPLETECONTROLLER --
	// -- PAYMENTMETHODGET
	PaymentMethodGetController *PaymentMethodGet.PaymentMethodGetController
	// PAYMENTMETHODGET --
	// -- USERGET
	UserGetController *UserGet.UserGetController
	// USERGET --
	// -- ITEMGROUPGET
	ItemGroupGetController *ItemGroupGet.ItemGroupGetController
	// ITEMGROUPGET --
	// -- PAYMENTMETHODDELETE
	PaymentMethodDeleteController *PaymentMethodDelete.PaymentMethodDeleteController
	// PAYMENTMETHODDELETE --
	// -- TOKENCHECK
	TokenCheckController *TokenCheck.TokenCheckController
	// TOKENCHECK --
	// -- ADDRESSADD
	AddressAddController *AddressAdd.AddressAddController
	// ADDRESSADD --
	// -- ADDRESSGET
	AddressGetController *AddressGet.AddressGetController
	// ADDRESSGET --
	// -- ADDRESSEDIT
	AddressEditController *AddressEdit.AddressEditController
	// ADDRESSEDIT --
}
func NewDependencies(db *gorm.DB) *Dependencies {

	// -- DEVICES
	deviceRepository := DevicesRepository.NewDevicesRepository(db)
	deviceusecase := DevicesUseCase.NewDevicesUseCase(deviceRepository)
	deviceController := DevicesController.NewDevicesController(deviceusecase)
	// DEVICES --

	// -- LOGINATTEMPT
	loginRepository := LoginRepository.NewLoginRepository(db)
	loginusecase := loginattempt.NewLoginUseCase(loginRepository)
	loginController := LoginController.NewLoginAttemptController(loginusecase)
	// LOGINATTEMPT --
	// -- LOGINCOMPLETE
	completeRepository := CompleteRepository.NewLoginCompleteRepository(db)
	completeusecase := logincomplete.NewLoginUseCase(completeRepository)
	completeController := LoginCompleteControllers.NewLoginCompleteController(completeusecase)
	// LOGINCOMPLETE --
	// -- USEREDIT
	editRepository := usereditRepository.NewUserEditRepository(db)
	editUseCase := useredit.NewUserEditUseCase(editRepository)
	editController := usereditController.NewUserEditController(editUseCase)
	// USEREDIT --
	// -- CHANGEPHONEATTEMPT
	changeRepository := ChangeRepository.NewChangeRepository(db)
	changeUseCase := changephoneattempt.NewChangeRepository(changeRepository)
	changeController := ChangePhoneController.NewChangeController(changeUseCase)
	// CHANGEPHONEATTEMPT --
	// -- CHANGEPHONECOMPLETE
	changeCompleteRepository := ChangePhoneCompleterepository.NewChangePhoneCompleteRepository(db)
	changecompleteUseCase := changephonecomplete.NewChangePhoneCompleteUseCase(changeCompleteRepository)
	changeCompleteController := CompleteController.NewChangePhoneCompleteController(changecompleteUseCase)
	// CHANGEPHONECOMPLETE --
	// -- GETITEM
	itemgetRepository := ItemGetRepository.NewItemGetRepository(db)
	itemUseCase := itemget.NewItemGetUseCase(itemgetRepository)
	itemGetController := ItemGet.NewItemGetController(itemUseCase)
	// GETITEM --
	// -- CARTGET
	cartGetRepository := CartGetRepository.NewCartGetRepository(db)
	cartUseCase := cartget.NewCartGetUseCase(cartGetRepository)
	cartGetContr := CartGetCont.NewCartGetController(cartUseCase)
	// CARTGET --
	// -- CARTITEMADD
	cartitemaddRepository := CartItemAddRepository.NewCartItemAddRepository(db)
	cartItemUseCase := cartitemadd.NewCartItemAddUseCase(cartitemaddRepository)
	cartitemController := CartItemAddController.NewCartItemAddController(cartItemUseCase)
	// CARTITEMADD --
	// -- CARTITEMGET
	cartitemGet := CartItemGetRepository.NewCartItemGetRepository(db)
	cartitemGetUseCase := cartitemget.NewCartItemGetUseCase(cartitemGet)
	cartitemGetController := CartItemGetController.NewCartItemGetController(cartitemGetUseCase)
	// CARTITEMGET --
	// -- ORDERADD
	orderaddRepository := OrderAddRepository.NewOrderAddRepository(db)
	orderaddUseCase := orderadd.NewOrderAddUseCase(orderaddRepository)
	orderaddController := OrderAddController.NewOrderAddController(orderaddUseCase)
	// ORDERADD --
	// -- ORDERGET
	ordergetRepository := OrderOperationrepository.NewOrderGetRepository(db)
	ordergetUseCase := orderget.NewOrderGetUseCase(ordergetRepository)
	ordergetController := OrderGetController.NewOrderGetController(ordergetUseCase)
	// ORDERGET --
	// -- ORDEROPERATIONGET
	orderoperationgetRepository := OrderOperationGetRepository.NewOrderOperationGetRepository(db)
	orderoperaitogetnUseCase := orderoperationget.NewOrderOperationUseCase(orderoperationgetRepository)
	orderoperaitongetController := OrderOperationGetConroller.NewOrderOperationGetController(orderoperaitogetnUseCase)
	// ORDEROPERATIONGET --
	// -- WEBHOOK
	webHookRepository := WebHookRepository.NewWebHookRepository(db)
	webHookUseCase := webhook.NewWebHookUseCase(webHookRepository)
	weHookController := WebHookController.NewWebHookController(webHookUseCase)
	// WEBHOOK --
	// -- PAYMENTMETHODADDATTEMPT
	paymentMethodAttemptRepository := PaymentMethodAttemptRepository.NewPaymentMethodAttemptRepository(db)
	paymentMethodAttemptUseCase := paymentmethodattempt.NewPaymentMethodAttemptUseCase(paymentMethodAttemptRepository)
	paymentMethodAttemptController := PaymentMethodAttemptController.NewPaymentMethodAttemptController(paymentMethodAttemptUseCase)
	// PAYMENTMETHODADDATTEMPT --
	// -- PAYMENTMETHODCOMPLETECONTROLLER
	paymentMethodCompleteRepository := PaymentMethodCompleteRepository.NewPaymentMethodCompleteRepository(db)
	paymentMethodCompleteUseCase := paymentmethodcomplete.NewPaymentMethodCompleteUseCase(paymentMethodCompleteRepository)
	paymentMethodController := PaymentMethodController.NewPaymentMethodCompleteController(paymentMethodCompleteUseCase)
	// PAYMENTMETHODCOMPLETECONTROLLER --
	// -- PAYMENTMETHODGET
	paymentMethodGetRepository := PaymentMethodGetRepository.NewPaymentMethodGetRepository(db)
	paymentMethodUseCase := paymentmethodget.NewPaymentMethodGetUseCase(paymentMethodGetRepository)
	paymentMethodgetController := PaymentMethodGet.NewPaymentMethodGetController(paymentMethodUseCase)
	// PAYMENTMETHODGET --
	// -- USERGET
	usergetRepository := UserGetRepository.NewUserGetRepository(db)
	usergetUseCase := userget.NewUserGetUseCase(usergetRepository)
	usergetController := UserGet.NewUserGetController(usergetUseCase)
	// USERGET --
	// -- ITEMGROUPGET
	itemgroupRepository := ItemGroupRepository.NewItemGroupsRepository(db)
	itemgroupUseCase := itemgroupget.NewItemGroupUseCase(itemgroupRepository)
	itemgroupGetController := ItemGroupGet.NewItemGroupGetController(itemgroupUseCase)
	// ITEMGROUPGET --
	// -- PAYMENTMETHODDELETE
	paymentMethoddeleteRepository := PaymentMethodDeleteRepository.NewPaymentMethodDeleteRepository(db)
	paymentMethodDeleteUseCase := paymentmethoddelete.NewPaymentMethodDeleteUsaCase(paymentMethoddeleteRepository)
	paymentMethodDeleteController := PaymentMethodDelete.NewMethodDeleteController(paymentMethodDeleteUseCase)
	// PAYMENTMETHODDELETE --
	// -- TOKENCHECK
	tokencheckRepository := TokenCheckRepository.NewTokenCheckRepository(db)
	tokencheckUseCase := tokencheck.NewTokenCheckUseCase(tokencheckRepository)
	tokenCheckController := TokenCheck.NewTokenCheckController(tokencheckUseCase)
	// TOKENCHECK --
	// -- ADDRESSADD
	addressaddRepo := AddressAddRepository.NewAddressAddRepository(db)
	addressaddUseCase := addressadd.NewAddressAddUseCase(addressaddRepo)
	addressAddController := AddressAdd.NewAddressAddController(addressaddUseCase)
	// ADDRESSADD --
	// -- ADDRESSGET
	addressgetRepository := AddressGetRepository.NewAddressGetRepository(db)
	addressgetUseCase := addressget.NewAddressGetUseCase(addressgetRepository)
	addressgetController := AddressGet.NewAddressGetController(addressgetUseCase)
	// ADDRESSGET --
	// -- ADDRESSEDIT
	addresseditRepository := AddressEditRepository.NewAddressEditRepository(db)
	addresseditUseCase := addressedit.NewAddressEditUseCase(addresseditRepository)
	addressEditController := AddressEdit.NewAddressEditController(addresseditUseCase)
	// ADDRESSEDIT --

	return &Dependencies{
		// -- DEVICES
		DeviceController: deviceController,
		// DEVICES --
		// -- LOGINATTEMPT
		LoginAttempt: loginController,
		// LOGINATTEMPT --
		// -- LOGINCOMPLETE
		LoginCompleteController: completeController,
		// LOGINCOMPLETE --
		// -- USEREDIT
		UserEditController: editController,
		// USEREDIT --
		// -- CHANGEPHONEATTEMPT
		ChangePhoneAttemptController: changeController,
		// CHANGEPHONEATTEMPT --
		// -- CHANGEPHONECOMPLETE
		ChangePhoneCompleteController: changeCompleteController,
		// CHANGEPHONECOMPLETE --
		// -- GETITEM
		ItemGetController: itemGetController,
		// GETITEM --
		// -- CARTGET
		CartController: cartGetContr,
		// CARTGET --
		// -- CARTITEMADD
		CartItemAddController: cartitemController,
		// CARTITEMADD --
		// -- CARTITEMGET
		CartItemGetController: cartitemGetController,
		// CARTITEMGET --
		// -- ORDERADD
		OrderAddController: orderaddController,
		// ORDERADD --
		// -- ORDERGET
		OrderGetController: ordergetController,
		// ORDERGET --
		// -- ORDEROPERATIONGET
		OrderOperationGetController:orderoperaitongetController,
		// ORDEROPERATIONGET --
		// -- WEBHOOK
		WebHookController: weHookController,
		// WEBHOOK --
		// -- PAYMENTMETHODADDATTEMPT
		PaymentMathodAddAttemptController: paymentMethodAttemptController,
		// PAYMENTMETHODADDATTEMPT --
		// -- PAYMENTMETHODCOMPLETECONTROLLER
		PaymentMethodCompleteController: paymentMethodController,
		// PAYMENTMETHODCOMPLETECONTROLLER --
		// -- PAYMENTMETHODGET
		PaymentMethodGetController: paymentMethodgetController,
		// PAYMENTMETHODGET --
		// -- USERGET
		UserGetController: usergetController,
		// USERGET --
		// -- ITEMGROUPGET
		ItemGroupGetController: itemgroupGetController,
		// ITEMGROUPGET --
		// -- PAYMENTMETHODDELETE
		PaymentMethodDeleteController: paymentMethodDeleteController,
		// PAYMENTMETHODDELETE --
		// -- TOKENCHECK
		TokenCheckController: tokenCheckController,
		// TOKENCHECK --
		// -- ADDRESSADD
		AddressAddController: addressAddController,
		// ADDRESSADD --
		// -- ADDRESSGET
		AddressGetController: addressgetController,
		// ADDRESSGET --
		// -- ADDRESSEDIT
		AddressEditController: addressEditController,
		// ADDRESSEDIT --
	}
}
// -- DEVICES
func (d *Dependencies) GetDevicesController() *DevicesController.DevicesController {
	return d.DeviceController
}
// DEVICES --

// -- LOGINATTEMPT
func (d *Dependencies) GetLoginAttemptController() *LoginController.LoginAttemptCotntroller {
	return d.LoginAttempt
}
// LOGINATTEMPT --

// -- LOGINCOMPLETE
func (d *Dependencies) GetLoginCompleteController() *LoginCompleteControllers.LoginCompleteController {
	return d.LoginCompleteController
}
// LOGINCOMPLETE --

// -- USEREDIT
func (d *Dependencies) GetUserEditController() *usereditController.UserEditController {
	return d.UserEditController
}
// USEREDIT --

// -- CHANGEPHONEATTEMPT
func (d *Dependencies) GetChangePhoneController() *ChangePhoneController.ChangeController {
	return d.ChangePhoneAttemptController
}
// CHANGEPHONEATTEMPT --

// -- CHANGEPHONECOMPLETE
func (d *Dependencies) GetChangePhoneCompleteController() *CompleteController.ChangePhoneCompleteController {
	return d.ChangePhoneCompleteController
}
// CHANGEPHONECOMPLETE --

// -- GETITEM
func (d *Dependencies) GetItemGetController() *ItemGet.ItemGetController {
	return d.ItemGetController
}
// GETITEM --

// -- CARTGET
func (d *Dependencies) GetCartGetController() *CartGetCont.CartGetController {
	return d.CartController
}
// CARTGET --

// -- CARTITEMADD
func (d *Dependencies) GetCartItemAddController() *CartItemAddController.CartItemAddController {
	return d.CartItemAddController
}
// CARTITEMADD --

// -- CARTITEMGET
func (d *Dependencies) GetCartItemGetController() *CartItemGetController.CartItemGetController {
	return d.CartItemGetController
}
// CARTITEMGET --

// -- ORDERADD
func (d *Dependencies) GetOrderAddController() *OrderAddController.OrderAddController {
	return d.OrderAddController
}
// ORDERADD --

// -- ORDERGET
func (d *Dependencies) GetOrderGetController() *OrderGetController.OrderGetController {
	return d.OrderGetController
}
// ORDERGET --

// -- ORDEROPERATIONGET
func (d *Dependencies) GetOrderOperationGetConrtroller() *OrderOperationGetConroller.OrderOperationGetController {
	return d.OrderOperationGetController
}
// ORDEROPERATIONGET --

// -- WEBHOOK
func (d *Dependencies) GetWebhookController() *WebHookController.WebHookController {
	return d.WebHookController
}
// WEBHOOK --

// -- PAYMENTMETHODADDATTEMPT
func (d *Dependencies) GetPaymentMethodAttemptController() *PaymentMethodAttemptController.PaymentMethodController {
	return d.PaymentMathodAddAttemptController
}
// PAYMENTMETHODADDATTEMPT --

// -- PAYMENTMETHODCOMPLETECONTROLLER
func (d *Dependencies) GetPaymentMethodCompleteController() *PaymentMethodController.PaymentMethodController {
	return d.PaymentMethodCompleteController
}
// PAYMENTMETHODCOMPLETECONTROLLER --

// -- PAYMENTMETHODGET
func (d *Dependencies) GetPaymentMethodGetController() *PaymentMethodGet.PaymentMethodGetController {
	return d.PaymentMethodGetController
}
// PAYMENTMETHODGET --

// -- USERGET
func (d *Dependencies) GetUserGetController() *UserGet.UserGetController {
	return d.UserGetController
}
// USERGET --

// -- ITEMGROUPGET
func (d *Dependencies) GetItemGroupGetController() *ItemGroupGet.ItemGroupGetController {
	return d.ItemGroupGetController
}
// ITEMGROUPGET --

// -- PAYMENTMETHODDELETE
func (d *Dependencies) GetPaymentMethodDeleteController() *PaymentMethodDelete.PaymentMethodDeleteController {
	return d.PaymentMethodDeleteController
}
// PAYMENTMETHODDELETE --

// -- TOKENCHECK
func (d *Dependencies) GetTokenCheckController() *TokenCheck.TokenCheckController {
	return d.TokenCheckController
}
// TOKENCHECK --

// -- ADDRESSADD
func (d *Dependencies) GetAddressAddController() *AddressAdd.AddressAddController {
	return d.AddressAddController
}
// ADDRESSADD --

// -- ADDRESSGET
func (d *Dependencies) GetAddressGetController() *AddressGet.AddressGetController {
	return d.AddressGetController
}
// ADDRESSGET --

// -- ADDRESSEDIT
func (d *Dependencies) GetAddressEditController() *AddressEdit.AddressEditController {
	return d.AddressEditController
}
// ADDRESSEDIT --