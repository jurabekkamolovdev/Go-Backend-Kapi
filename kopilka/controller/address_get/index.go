package addressget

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

type AddressGetController struct {
	AddressGetController interfaces.AddressGetUseCaseInterface
}

func NewAddressGetController(address interfaces.AddressGetUseCaseInterface) *AddressGetController {
	return &AddressGetController{
		AddressGetController: address,
	}
}

func (a *AddressGetController) AddressGet(context *Gin.Context) {
	userID := GetUserID(context)
	var req kapilka_request.DeliveryAddressGet
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	response, total, err := a.AddressGetController.AddressGet(userID, &req)
	if err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	pageSize := req.Limit - req.Offset
	context.JSON(200, kapilka_response.Pagination{
		Ok: true,
		Result: []interface{}{response},
		NextOffset: pageSize,
		Total: total,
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