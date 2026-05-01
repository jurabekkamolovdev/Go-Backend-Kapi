package tokencheck

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	"strings"

	Gin "github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenCheckController struct {
	TokenCheckController interfaces.TokenCheckUseCaseInterface
}

func NewTokenCheckController(token interfaces.TokenCheckUseCaseInterface) *TokenCheckController {
	return &TokenCheckController{
		TokenCheckController: token,
	}
}

func (t *TokenCheckController) TokenCheck(context *Gin.Context) {
	userID := GetUserID(context)
	deviceID := GetDeviceID(context)
	if err := t.TokenCheckController.TokenCheck(userID, deviceID); err != nil {
		context.JSON(200, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(200, kapilka_response.KapilkaResponse{
		Ok: true,
		Result: []interface{}{},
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

func GetDeviceID(c *Gin.Context) uuid.UUID {
	tokenString := c.GetHeader("Device-Id")
	if tokenString == "" {
		return uuid.UUID{}
	}
	uuid, _ := uuid.Parse(tokenString)
	return uuid
}