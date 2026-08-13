package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/guddu/cart-nest/services/auth-service/config"
	"github.com/guddu/cart-nest/services/auth-service/repository"
	"github.com/guddu/cart-nest/services/auth-service/routes"
)

func main() {

	cfg := config.LoadConfig()

	db, err := repository.ConnectDatabase(cfg.DatabaseURL)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("Connected to Aiven PostgreSQL")

	router := gin.Default()

	routes.SetupRoutes(router, db)

	log.Println("Auth Service running on port:", cfg.Port)

	router.Run(":" + cfg.Port)
}