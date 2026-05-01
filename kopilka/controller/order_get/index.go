package orderget

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	OrderGetUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type OrderGetController struct {
	OrderGetController OrderGetUseCase.OrderGetUseCaseInterface
}

func NewOrderGetController(orderUseCase OrderGetUseCase.OrderGetUseCaseInterface) *OrderGetController {
	return &OrderGetController{
		OrderGetController: orderUseCase,
	}
}

func (o *OrderGetController) OrderGet(context *gin.Context) {
	userID := GetUserID(context)
	var req kapilka_request.OrderGetRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	orders, total, err := o.OrderGetController.OrderGet(&req, userID)
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	totalPages := int64(req.Limit + req.Offset)
	if totalPages >= total {
		totalPages = 0
	}
	context.JSON(http.StatusOK, kapilka_response.Pagination{
		Ok: true,
		Result: []interface{}{orders},
		Total: total,
		NextOffset: totalPages,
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