package loginattempt

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	LoginUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"

	Gin "github.com/gin-gonic/gin"
)

type LoginAttemptCotntroller struct {
	LoginAttemptCotntroller LoginUseCase.LoginAttemptUseCaseInterface
}

func NewLoginAttemptController(loginUseCase LoginUseCase.LoginAttemptUseCaseInterface) *LoginAttemptCotntroller {
	return &LoginAttemptCotntroller{
		LoginAttemptCotntroller: loginUseCase,
	}
}

func (l *LoginAttemptCotntroller) CreateLginAttempt(context *Gin.Context) {
	var req kapilka_request.Attempt
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	if err := l.LoginAttemptCotntroller.CreateLoginAttempt(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{req},
	})
}