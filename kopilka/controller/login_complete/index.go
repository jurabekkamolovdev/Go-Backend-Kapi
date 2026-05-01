package logincomplete

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	"net/http"

	Gin "github.com/gin-gonic/gin"
)

type LoginCompleteController struct {
	LoginCompleteController interfaces.LoginCompleteUseCaseInterface
}

func NewLoginCompleteController(loginUseCase interfaces.LoginCompleteUseCaseInterface) *LoginCompleteController {
	return &LoginCompleteController{
		LoginCompleteController: loginUseCase,
	}
}

func (l *LoginCompleteController) LoginComplete(context *Gin.Context) {
	var req kapilka_request.Attempt
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	user, err := l.LoginCompleteController.LoginComplete(&req)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{user},
	})
}