package main

import (
	"cafe/internal/config"
	"cafe/internal/handler"
	"cafe/internal/models"
	"cafe/internal/repository"
	"cafe/internal/routes"
	"cafe/internal/service"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// setup db
	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{})

	// DI
	userRepo := repository.NewUserRepositoryImpl(config.DB)
	authService := service.NewAuthServiceImpl(userRepo)
	authHandler := handler.NewAuthHandlerImpl(authService)

	menuRepo := repository.NewMenuRepositoryImpl(config.DB)
	menuService := service.NewMenuServiceImpl(menuRepo)
	menuHandler := handler.NewMenuHandler(menuService)

	// setup routing
	r := gin.Default()
	routes.SetupRoutes(r, authHandler, menuHandler)

	// Run server
	port := os.Getenv("PORT")
	r.Run(":" + port)

}
