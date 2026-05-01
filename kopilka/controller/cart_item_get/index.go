package cartitemget

import (
	"kapilka/kopilka/store/models/response/kapilka_response"
	CartItemGetUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CartItemGetController struct {
	cartItemGetController CartItemGetUseCase.CartItemGetUseCaseInterface
}

func NewCartItemGetController(cartItem CartItemGetUseCase.CartItemGetUseCaseInterface) *CartItemGetController {
	return &CartItemGetController{
		cartItemGetController: cartItem,
	}
}

func (c *CartItemGetController) CartItemGet(context *gin.Context) {
	deviceID := GetDeviceID(context)
	resp, err := c.cartItemGetController.CartItemGet(deviceID)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: resp,
	})
}

func GetDeviceID(context *gin.Context) uuid.UUID {
	tokenString := context.GetHeader("Device-Id")
	if tokenString == "" {
		return uuid.UUID{}
	}
	uuid, _ := uuid.Parse(tokenString)
	return uuid
}