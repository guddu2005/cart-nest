package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/guddu/cart-nest/api-gateway/config"
	"github.com/guddu/cart-nest/api-gateway/middleware"
	"github.com/guddu/cart-nest/api-gateway/routes"
)

func main(){
	cfg := config.LoadConfig()
	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	routes.SetupRoutes(router)


	fmt.Println("API Gateway running on port", cfg.GatewayPort)
	router.Run(":" + cfg.GatewayPort)
}