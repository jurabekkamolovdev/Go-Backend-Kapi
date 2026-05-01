package paymentmethodget

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/response/kapilka_response"
	PaymentMethodGetUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"
	"strings"

	Gin "github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type PaymentMethodGetController struct {
	PaymentMethodGetController PaymentMethodGetUseCase.PaymentMethodGetUseCaseInterface
}

func NewPaymentMethodGetController(p PaymentMethodGetUseCase.PaymentMethodGetUseCaseInterface) *PaymentMethodGetController {
	return &PaymentMethodGetController{
		PaymentMethodGetController: p,
	}
}

func (p *PaymentMethodGetController) PaymentMethodGet(context *Gin.Context) {
	userID := GetUserID(context)
	data, err := p.PaymentMethodGetController.PaymentMethodGet(userID)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{data},
	})
}

func GetUserID(context *Gin.Context) uint {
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