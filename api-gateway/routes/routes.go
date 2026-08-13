package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/guddu/cart-nest/api-gateway/proxy"
)

func SetupRoutes(router *gin.Engine) {
	authProxy := proxy.CreateProxy("http://localhost:8081")

	router.Any("/api/auth/*path", authProxy)

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Cart-Nest API Gateway is running",
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})
}