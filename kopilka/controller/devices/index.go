package devices

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	DevicesUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"

	Gin "github.com/gin-gonic/gin"
)


type DevicesController struct {
	DevicesController DevicesUseCase.DevicesUseCaseIneterface
}

func NewDevicesController(deviceusecase DevicesUseCase.DevicesUseCaseIneterface) *DevicesController {
	return &DevicesController{
		DevicesController: deviceusecase,
	}
}

func (d *DevicesController) CreateDevice(context *Gin.Context) {
	var req kapilka_request.HomeRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	if err := d.DevicesController.CreateDevice(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{},
	})
}