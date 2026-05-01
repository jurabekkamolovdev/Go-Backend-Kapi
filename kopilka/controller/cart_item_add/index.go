package cartitemadd

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	CartItemUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CartItemAddController struct {
	CartItemAddController CartItemUseCase.CartItemAddUseCaseInterface
}

func NewCartItemAddController(cartUseCase CartItemUseCase.CartItemAddUseCaseInterface) *CartItemAddController {
	return &CartItemAddController{
		CartItemAddController: cartUseCase,
	}
}

func (c *CartItemAddController) CartItemAdd(context *gin.Context) {
	deviceID := GetDeviceID(context)
	var req kapilka_request.CartItemAddRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	resp, err := c.CartItemAddController.CartItemAdd(&req, deviceID)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{resp},
	})
}

func GetDeviceID(c *gin.Context) uuid.UUID {
	tokenString := c.GetHeader("Device-Id")
	if tokenString == "" {
		return uuid.UUID{}
	}
	uuid, _ := uuid.Parse(tokenString)
	return uuid
}