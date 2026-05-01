package cartget

import (
	"kapilka/kopilka/store/models/response/kapilka_response"
	CartGetUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CartGetController struct {
	CartGetController CartGetUseCase.CartGetUseCaseInterface
}

// Create a new controller for path CartGet
func NewCartGetController(cartGetUseCase CartGetUseCase.CartGetUseCaseInterface) *CartGetController {
	return &CartGetController{
		CartGetController: cartGetUseCase,
	}
}

func (c *CartGetController) CartGet(context *gin.Context) {
	deviceID := GetDeviceID(context)
	cart, err := c.CartGetController.CartGet(deviceID)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{cart},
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