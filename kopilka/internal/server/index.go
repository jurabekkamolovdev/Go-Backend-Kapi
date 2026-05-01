package server

import (
	"kapilka/kopilka/infrastructe/dependencies"
	"kapilka/kopilka/internal/router"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "kapilka/docs/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	router *gin.Engine
	dpns *dependencies.Dependencies
}
func NewServer(dpns *dependencies.Dependencies) *Server {
	gin.SetMode(gin.Mode())
	// gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{"POST", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	server := &Server{
		router: router,
		dpns: dpns,
	}
	server.setUpRouters()
	return server
}

func (s *Server) setUpRouters() {
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(200, kapilka_response.KapilkaResponse{
			Ok: true,
			Result: []interface{}{},
		})
	})
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.SetUpDevicesRouter(s.router, s.dpns.GetDevicesController())
	router.SetUpLoginAttemptRouter(s.router, s.dpns.GetLoginAttemptController())
	router.SetUpLoginCompleteRouter(s.router, s.dpns.GetLoginCompleteController())
	router.SetUpUserEditRouter(s.router, s.dpns.GetUserEditController())
	router.SetUpChangePhoneRouter(s.router, s.dpns.GetChangePhoneController())
	router.SetUpChangePhoneCompleteRouter(s.router, s.dpns.GetChangePhoneCompleteController())
	router.SetUpItemGetRouter(s.router, s.dpns.GetItemGetController())
	router.SetUpCartGetRouter(s.router, s.dpns.GetCartGetController())
	router.SetUpCartItemAddRouter(s.router, s.dpns.GetCartItemAddController())
	router.SetUpCartItemGetRouter(s.router, s.dpns.GetCartItemGetController())
	router.SetUpOrderAddRouter(s.router, s.dpns.GetOrderAddController())
	router.SetUpOrderGetRouter(s.router, s.dpns.GetOrderGetController())
	router.SetUpOrderOperationGetRouter(s.router, s.dpns.GetOrderOperationGetConrtroller())
	router.SetUpWebHookRouter(s.router, s.dpns.GetWebhookController())
	router.SetUpPaymentMethodAttemptRouter(s.router, s.dpns.GetPaymentMethodAttemptController())
	router.SetUpPaymentMethodCompleteRouter(s.router, s.dpns.GetPaymentMethodCompleteController())
	router.SetUpPaymentMethodGetRouter(s.router, s.dpns.GetPaymentMethodGetController())
	router.SetUpUserGetRouter(s.router, s.dpns.GetUserGetController())
	router.SetUpItemGroupGetRouter(s.router, s.dpns.GetItemGroupGetController())
	router.SetUpPaymentMethodDeleteRouter(s.router, s.dpns.GetPaymentMethodDeleteController())
	router.SetUpTokenCheckRouter(s.router, s.dpns.GetTokenCheckController())
	router.SetUpAddressAddRouter(s.router, s.dpns.GetAddressAddController())
	router.SetUpAddressGetRouter(s.router, s.dpns.GetAddressGetController())
	router.SetUpAddressEditRouter(s.router, s.dpns.GetAddressEditController())
}

func (s *Server) Start(port string) error {
	log.Printf("Server %s portida ishlamoqda...", port)
	return s.router.Run(port)
}