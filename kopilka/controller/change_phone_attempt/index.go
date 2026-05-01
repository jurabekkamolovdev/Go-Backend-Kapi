package changephoneattempt

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	changeUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type ChangeController struct {
	ChangeController changeUseCase.ChangePhoneAttemptUseCaseInterface
}

func NewChangeController(change changeUseCase.ChangePhoneAttemptUseCaseInterface) *ChangeController {
	return &ChangeController{
		ChangeController: change,
	}
}

func (c *ChangeController) Change(context *gin.Context) {
	userID := GetUserID(context)
	var req kapilka_request.ChangePhoneAttempt
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	if err := c.ChangeController.Change(&req, userID); err != nil {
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

func GetUserID(context *gin.Context) uint {
	tokenString := context.GetHeader("Authorization")
	if tokenString == "" {
		return 0
	}
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	conf, _ := store.LoadConfig()
	secret := []byte(conf.GetJwtkey())
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return secret, nil
    })
    if err != nil || !token.Valid {
        return 0
    }
    if claims, ok := token.Claims.(jwt.MapClaims); ok {
        if uid, ok := claims["user_id"].(float64); ok {
            return uint(uid)
        }
    }
    return 0
}