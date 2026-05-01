package router

import (
	addressadd "kapilka/kopilka/controller/address_add"
	addressedit "kapilka/kopilka/controller/address_edit"
	addressget "kapilka/kopilka/controller/address_get"
	cartget "kapilka/kopilka/controller/cart_get"
	cartitemadd "kapilka/kopilka/controller/cart_item_add"
	cartitemget "kapilka/kopilka/controller/cart_item_get"
	changephoneattempt "kapilka/kopilka/controller/change_phone_attempt"
	changephonecomplete "kapilka/kopilka/controller/change_phone_complete"
	"kapilka/kopilka/controller/devices"
	itemget "kapilka/kopilka/controller/item_get"
	itemgroupget "kapilka/kopilka/controller/item_group_get"
	loginattempt "kapilka/kopilka/controller/login_attempt"
	logincomplete "kapilka/kopilka/controller/login_complete"
	orderadd "kapilka/kopilka/controller/order_add"
	orderget "kapilka/kopilka/controller/order_get"
	orderoperationget "kapilka/kopilka/controller/order_operation_get"
	paymentmethodattempt "kapilka/kopilka/controller/payment_method_attempt"
	paymentmethodcomplete "kapilka/kopilka/controller/payment_method_complete"
	paymentmethoddelete "kapilka/kopilka/controller/payment_method_delete"
	paymentmethodget "kapilka/kopilka/controller/payment_method_get"
	tokencheck "kapilka/kopilka/controller/token_check"
	useredit "kapilka/kopilka/controller/user_edit"
	userget "kapilka/kopilka/controller/user_get"
	webhook "kapilka/kopilka/controller/web_hook"

	"github.com/gin-gonic/gin"
)

// SetUpDevicesRouter godoc
// @Summary Register a new device
// @Description Create a new device in the system
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Device
// @Accept json
// @Produce json
// @Param device body kapilka_request.HomeRequest true "Device info"
// @Success 200 {object} kapilka_request.HomeRequest
// @Router /api/v1/Device/Register [post]
func SetUpDevicesRouter(router *gin.Engine, DeviceController *devices.DevicesController) {
	api := router.Group("/api/v1")
	{
		device := api.Group("/Device/Register")
		{
			device.POST("/", DeviceController.CreateDevice)				// POST /api/v1/Device/Register
		}
	}
}

// SetUpLoginAttemptRouter godoc
// @Summary User creation initiation
// @Description Initial step in user creation
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Login Attempt
// @Accept json
// @Produce json
// @Param login body kapilka_request.Attempt true "Login info"
// @Success 200 {object} kapilka_request.Attempt
// @Router /api/v1/Login/Attempt [post]
func SetUpLoginAttemptRouter(router *gin.Engine, LoginAttemptController *loginattempt.LoginAttemptCotntroller) {
	api := router.Group("/api/v1")
	{
		login := api.Group("/Login/Attempt")
		{
			login.POST("/", LoginAttemptController.CreateLginAttempt)	// POST /api/v1/Login/Attempt
		}
	}
}

// SetUpLoginCompleteRouter godoc
// @Summary Completion of the first stage of user creation
// @Description Confirm user's phone number
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Login Complete
// @Accept json
// @Produce json
// @Param login body kapilka_request.Attempt true "Login info"
// @Success 200 {object} kapilka_response.User
// @Router /api/v1/Login/Complete [post]
func SetUpLoginCompleteRouter(router *gin.Engine, LoginCompleteController *logincomplete.LoginCompleteController) {
	api := router.Group("/api/v1")
	{
		complete := api.Group("/Login/Complete")
		{
			complete.POST("/", LoginCompleteController.LoginComplete)	// POST	/api/v1/Login/Complete
		}
	}
}

// SetUpUserEditRouter godoc
// @Summary Final step in user creation
// @Description Confirm user details
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags User Edit
// @Accept json
// @Produce json
// @Param login body kapilka_request.Attempt true "Login info"
// @Success 200 {object} kapilka_response.User
// @Router /api/v1/User/Edit [post]
func SetUpUserEditRouter(router *gin.Engine, UserEditController *useredit.UserEditController) {
	api := router.Group("/api/v1")
	{
		edit := api.Group("/User/Edit")
		{
			edit.POST("/", UserEditController.UserEdit)		// POST	/api/v1/User/Edit
		}
	}
}

// SetUpChangePhoneRouter godoc
// @Summary First step in updating user information
// @Description Update user's phone number
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Change Phone Attempt
// @Accept json
// @Produce json
// @Param login body kapilka_request.ChangePhoneAttempt true "Login info"
// @Success 200 {object} kapilka_request.ChangePhoneAttempt
// @Router /api/v1/User/ChangePhoneAttempt [post]
func SetUpChangePhoneRouter(router *gin.Engine, ChangePhoneController *changephoneattempt.ChangeController) {
	api := router.Group("/api/v1")
	{
		change := api.Group("/User/ChangePhoneAttempt")
		{
			change.POST("/", ChangePhoneController.Change)	// POST /api/v1/User/ChangePhoneAttempt
		}
	}
}

// SetUpChangePhoneCompleteRouter godoc
// @Summary Second step in updating user information
// @Description Confirm the user's phone number change
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Change Phone Complete
// @Accept json
// @Produce json
// @Param login body kapilka_request.ChangePhoneAttempt true "Login info"
// @Success 200 {object} kapilka_response.User
// @Router /api/v1/User/ChangePhoneComplete [post]
func SetUpChangePhoneCompleteRouter(router *gin.Engine, ChangePhoneController *changephonecomplete.ChangePhoneCompleteController) {
	api := router.Group("/api/v1")
	{
		complete := api.Group("/User/ChangePhoneComplete")
		{
			complete.POST("/", ChangePhoneController.Complete)		// POST /api/v1/User/ChangePhoneComplete
		}
	}
}

// SetUpItemGetRouter godoc
// @Summary Retrieve items
// @Description We use pagination to fetch items
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Item Get
// @Accept json
// @Produce json
// @Param item body kapilka_request.ItemGetRequest true "Item info"
// @Success 200 {object} kapilka_response.Items
// @Router /api/v1/Item/Get [post]
func SetUpItemGetRouter(router *gin.Engine, ItemGetController *itemget.ItemGetController) {
	api := router.Group("/api/v1")
	{
		item := api.Group("/Item/Get")
		{
			item.POST("/", ItemGetController.GetItems)				// POST /api/v1/Item/Get
		}
	}
}

// SetUpCartGetRouter godoc
// @Summary Automatically create a cart for the user
// @Description Automatically create and provide a cart to the user
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Cart Get
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.Carts
// @Router /api/v1/Cart/Get [post]
func SetUpCartGetRouter(router *gin.Engine, CartGetController *cartget.CartGetController) {
	api := router.Group("/api/v1")
	{
		cart := api.Group("/Cart/Get")
		{
			cart.POST("/", CartGetController.CartGet)		// POST /api/v1/Cart/Get
		}
	}
}

// SetUpCartItemAddRouter godoc
// @Summary Add items to the cart
// @Description Add user items to the created cart
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Cart Item Add
// @Accept json
// @Produce json
// @Param cart body kapilka_request.CartItemAddRequest true "Cart info"
// @Success 200 {object} kapilka_response.CartItems
// @Router /api/v1/CartItem/Add [post]
func SetUpCartItemAddRouter(router *gin.Engine, CartItemAddController *cartitemadd.CartItemAddController) {
	api := router.Group("/api/v1")
	{
		cartItemadd := api.Group("/CartItem/Add")
		{
			cartItemadd.POST("/", CartItemAddController.CartItemAdd)	// POST /api/v1/CartItem/Add
		}
	}
}

// SetUpCartItemGetRouter godoc
// @Summary Allow the user to view items in the cart
// @Description Provide the user with items currently in the cart
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Cart Item Get
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.CartItems
// @Router /api/v1/CartItem/Get [post]
func SetUpCartItemGetRouter(router *gin.Engine, CartItemGetController *cartitemget.CartItemGetController) {
	api := router.Group("/api/v1")
	{
		cartItemget := api.Group("/CartItem/Get")
		{
			cartItemget.POST("/", CartItemGetController.CartItemGet)	// POST /api/v1/CartItem/Get
		}
	}
}

// SetUpOrderAddRouter godoc
// @Summary Allow users to place orders
// @Description Enable users to perform order placement operations
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Order Add
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.Orders
// @Router /api/v1/Order/Add [post]
func SetUpOrderAddRouter(router *gin.Engine, OrderAddController *orderadd.OrderAddController) {
	api := router.Group("/api/v1")
	{
		orderadd := api.Group("/Order/Add")
		{
			orderadd.POST("/", OrderAddController.OrderAdd)	// POST /api/v1/Order/Add
		}
	}
}

// SetUpOrderGetRouter godoc
// @Summary Allow users to view their orders
// @Description Enable users to view orders they have placed
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Order Get
// @Accept json
// @Produce json
// @Param order body kapilka_request.OrderGetRequest true "Order info"
// @Success 200 {object} kapilka_response.Orders
// @Router /api/v1/Order/Get [post]
func SetUpOrderGetRouter(router *gin.Engine, OrderGetController *orderget.OrderGetController) {
	api := router.Group("/api/v1")
	{
		orderget := api.Group("/Order/Get")
		{
			orderget.POST("/", OrderGetController.OrderGet)	// POST /api/v1/Order/Get
		}
	}
}

// SetUpOrderOperationGetRouter godoc
// @Summary Allow viewing order operations
// @Description Enable users to view operations related to their orders
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Order Operations Get
// @Accept json
// @Produce json
// @Param order body kapilka_request.OrderOperationsRequest true "Order info"
// @Success 200 {object} kapilka_response.OrderOperations
// @Router /api/v1/OrderOperation/Get [post]
func SetUpOrderOperationGetRouter(router *gin.Engine, OrderOperationGetController *orderoperationget.OrderOperationGetController) {
	api := router.Group("/api/v1")
	{
		orderoperationget := api.Group("/OrderOperation/Get")
		{
			orderoperationget.POST("/", OrderOperationGetController.OrderOperationGet)	// POST /api/v1/OrderOperation/Get
		}
	}
}

func SetUpWebHookRouter(router *gin.Engine, WebHookController *webhook.WebHookController) {
	api := router.Group("/api/v1")
	{
		webhook := api.Group("/webhook")
		{
			webhook.POST("/", WebHookController.WebHook)	// POST /api/v1/webhook
		}
	}
}

// SetUpPaymentMethodAttemptRouter godoc
// @Summary Collect user's payment card information
// @Description Users provide their payment card information
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Payment Method Attempt
// @Accept json
// @Produce json
// @Param payment body kapilka_request.PaymentMethodRequest true "Payment info"
// @Success 200
// @Router /api/v1/PaymentMethod/AddAttempt [post]
func SetUpPaymentMethodAttemptRouter(router *gin.Engine, PaymentMethodController *paymentmethodattempt.PaymentMethodController) {
	api := router.Group("/api/v1")
	{
		paymentAttempt := api.Group("/PaymentMethod/AddAttempt")
		{
			paymentAttempt.POST("/", PaymentMethodController.PaymentMethodAttempt) // POST /api/v1/PaymentMethod/AddAttempt
		}
	}
}

// SetUpPaymentMethodCompleteRouter godoc
// @Summary Confirm user's card via SMS code
// @Description Receive the SMS code sent to the user
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Payment Method Complete
// @Accept json
// @Produce json
// @Param payment body kapilka_request.PaymentMethodRequest true "Payment info"
// @Success 200
// @Router /api/v1/PaymentMethod/Complete [post]
func SetUpPaymentMethodCompleteRouter(router *gin.Engine, PaymentMethodCompleteController *paymentmethodcomplete.PaymentMethodController) {
	api := router.Group("/api/v1")
	{
		paymentMethod := api.Group("/PaymentMethod/Complete")
		{
			paymentMethod.POST("/", PaymentMethodCompleteController.PaymentMethod) // POST /api/v1/PaymentMethod/Complete
		}
	}
}

// SetUpPaymentMethodGetRouter godoc
// @Summary Allow users to view their added card information
// @Description Provide users with their saved card details
// @Tags User
// @Security BearerAuth
// @Security DeviceID
// @Tags Payment Method Get
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.PaymentMethod
// @Router /api/v1/PaymentMethod/Get [post]
func SetUpPaymentMethodGetRouter(router *gin.Engine, PaymentMethodGetController *paymentmethodget.PaymentMethodGetController) {
	api := router.Group("/api/v1")
	{
		paymentGet := api.Group("/PaymentMethod/Get")
		{
			paymentGet.POST("/", PaymentMethodGetController.PaymentMethodGet) // POST /api/v1/PaymentMethod/Get
		}
	}
}

// SetUpUserGetRouter godoc
// @Summary Get user's saved card information
// @Description Returns all payment cards saved by the user
// @Tags User Get
// @Security BearerAuth
// @Security DeviceID
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.RUser
// @Router /api/v1/User/Get [post]
func SetUpUserGetRouter(router *gin.Engine, UserGet *userget.UserGetController) {
	api := router.Group("/api/v1")
	{
		userget := api.Group("/User/Get")
		{
			userget.POST("/", UserGet.UserGet) // POST /api/v1/User/Get
		}
	}
}

// SetUpItemGroupGetRouter godoc
// @Summary Get item groups
// @Description Returns the list of all item groups available to the user
// @Tags Item Group Get
// @Security BearerAuth
// @Security DeviceID
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.ItemGroups
// @Router /api/v1/ItemGroup/Get [post]
func SetUpItemGroupGetRouter(router *gin.Engine, ItemGroup *itemgroupget.ItemGroupGetController) {
	api := router.Group("/api/v1")
	{
		itemgroup := api.Group("/ItemGroup/Get")
		{
			itemgroup.POST("/", ItemGroup.ItemGroupGet) // POST /api/v1/ItemGroup/Get
		}
	}
}

// SetUpPaymentMethodDeleteRouter godoc
// @Summary Delete user's payment method
// @Description Deletes a saved payment method belonging to the user
// @Tags Payment Method Delete
// @Security BearerAuth
// @Security DeviceID
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.KapilkaResponse
// @Router /api/v1/PaymentMethod/Delete [post]
func SetUpPaymentMethodDeleteRouter(router *gin.Engine, PaymentMethodDelete *paymentmethoddelete.PaymentMethodDeleteController) {
	api := router.Group("/api/v1")
	{
		payment := api.Group("/PaymentMethod/Delete")
		{
			payment.POST("/", PaymentMethodDelete.PaymentMethodDelete) // POST /api/v1/PaymentMethod/Delete
		}
	}
}

// SetUpTokenCheckRouter godoc
// @Summary Проверка токена
// @Description Проверяет валидность пользовательского токена
// @Tags Token Check
// @Security BearerAuth
// @Security DeviceID
// @Accept json
// @Produce json
// @Success 200 {object} kapilka_response.KapilkaResponse
// @Router /api/v1/Token/Check [post]
func SetUpTokenCheckRouter(router *gin.Engine, TokenCheck *tokencheck.TokenCheckController) {
	api := router.Group("/api/v1")
	{
		token := api.Group("/Token/Check")
		{
			token.POST("/", TokenCheck.TokenCheck)  // POST /api/v1/Token/Check
		}
	}
}

func SetUpAddressAddRouter(router *gin.Engine, AddressAdd *addressadd.AddressAddController) {
	api := router.Group("/api/v1")
	{
		address := api.Group("/Address/Add")
		{
			address.POST("/", AddressAdd.AddressAdd) // POST /api/v1/Address/Add
		}
	}
}

func SetUpAddressGetRouter(router *gin.Engine, AddressGet *addressget.AddressGetController) {
	api := router.Group("/api/v1")
	{
		address := api.Group("/Address/Get")
		{
			address.POST("/", AddressGet.AddressGet) // POST /api/v1/Address/Get
		}
	}
}

func SetUpAddressEditRouter(router *gin.Engine, AddressEdit *addressedit.AddressEditController) {
	api := router.Group("/api/v1")
	{
		address := api.Group("/Address/Edit")
		{
			address.POST("/", AddressEdit.AddressEdit)  // POST /api/v1/Address/Edit
		}
	}
}