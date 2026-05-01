package orderadd

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	OrderAddUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type OrderAddController struct {
	OrderAddController OrderAddUseCase.OrderAddUseCaseInterface
}

func NewOrderAddController(orderUseCase OrderAddUseCase.OrderAddUseCaseInterface) *OrderAddController {
	return &OrderAddController{
		OrderAddController: orderUseCase,
	}
}

func (o *OrderAddController) OrderAdd(context *gin.Context) {
	deviceID := GetDeviceID(context)
	getUserID := GetUserID(context)
	
	var req kapilka_request.OrderAddRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	order, err := o.OrderAddController.OrderAdd(deviceID, getUserID, &req)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{order},
	})
}

func GetDeviceID(context *gin.Context) uuid.UUID {
	tokenString := context.GetHeader("Device-Id")
	if tokenString == "" {
		return uuid.UUID{}
	}
	uuid, _ := uuid.Parse(tokenString)
	return uuid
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