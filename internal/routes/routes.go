package routes

import (
	"cafe/internal/handler"
	"cafe/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, authHandler *handler.AuthHandler, menuHandler *handler.MenuHandler) {
	// Health check
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API is running"})
	})

	// API
	api := r.Group("/api/")

	// API/AUTH
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.GET("/verify-email", authHandler.VerifyEmail)
	auth.POST("/login", authHandler.Login)

	authProtected := auth.Group("/")
	authProtected.Use(middleware.AuthMiddleware())
	authProtected.POST("/logout", authHandler.Logout)

	// API/MENU
	menuProtected := api.Group("/menu")
	menuProtected.Use(middleware.AuthMiddleware())
	menuProtected.Use(middleware.RequireRole("ADMIN"))

	menuProtected.POST("/food", menuHandler.CreateFood)
	menuProtected.PATCH("/menus/:menu_id", menuHandler.UpdateMenu)
	menuProtected.PATCH("/branch-menus/:menu_id", menuHandler.UpdateBranchMenu)

}
