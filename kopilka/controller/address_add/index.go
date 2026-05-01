package addressadd

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	"strings"

	Gin "github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AddressAddController struct {
	AddressAddController interfaces.AddressAddUseCaseInterface
}

func NewAddressAddController(address interfaces.AddressAddUseCaseInterface) *AddressAddController {
	return &AddressAddController{
		AddressAddController: address,
	}
}

func (a *AddressAddController) AddressAdd(context *Gin.Context) {
	userID := GetUserID(context)
	var req kapilka_request.DeliveryAddress
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	resp, err := a.AddressAddController.AddressAdd(userID, &req)
	if err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(200, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{resp},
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