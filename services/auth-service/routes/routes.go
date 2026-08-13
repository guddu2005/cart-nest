package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/guddu/cart-nest/services/auth-service/handlers"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(router *gin.Engine, db *pgxpool.Pool) {

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "auth-service",
			"status":  "UP",
		})
	})

	router.POST("/register", handlers.Register(db))
}