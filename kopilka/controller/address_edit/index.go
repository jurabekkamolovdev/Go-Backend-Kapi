package addressedit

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

type AddressEditController struct {
	AddressEditController interfaces.AddressEditUseCaseInterface
}

func NewAddressEditController(address interfaces.AddressEditUseCaseInterface) *AddressEditController {
	return &AddressEditController{
		AddressEditController: address,
	}
}

func (a *AddressEditController) AddressEdit(context *Gin.Context) {
	userID := GetUserID(context)
	var req kapilka_request.DeliveryAddressEdit
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	fmt.Println("data: ", req)
	result, err := a.AddressEditController.AddressEdit(userID, &req)
	if err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(200, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{result},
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