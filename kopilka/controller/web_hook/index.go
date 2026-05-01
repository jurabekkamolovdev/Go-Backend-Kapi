package webhook

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	WebHookUseCaseInterface "kapilka/kopilka/usecase/interfaces"
	"net/http"

	Gin "github.com/gin-gonic/gin"
)

type WebHookController struct {
	WebHookUseCase WebHookUseCaseInterface.WebHookUseCaseInterface
}

func NewWebHookController(webhookusecase WebHookUseCaseInterface.WebHookUseCaseInterface) *WebHookController {
	return &WebHookController{
		WebHookUseCase: webhookusecase,
	}
}

func (w *WebHookController) WebHook(context *Gin.Context) {
	var req kapilka_request.WebHook
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	if err := w.WebHookUseCase.WebHookUseCase(&req); err != nil {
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