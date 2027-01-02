package main

import (
	"cafe-pos-backend/database"
	"cafe-pos-backend/handlers"
	"cafe-pos-backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	database.Connect()

	r := gin.Default()

	api := r.Group("/api/v1")
	{
		// Public
		api.POST("/auth/register", handlers.Register)
		api.POST("/auth/login", handlers.Login)
		api.GET("/menus", handlers.GetMenus)
		api.GET("/menus/:id", handlers.GetMenuByID)

		// Admin and Cashier
		protected := api.Group("/").Use(middleware.AuthRequired())
		{
			protected.GET("/orders", handlers.GetOrders)
			protected.POST("/orders", handlers.CreateOrder)
			protected.PATCH("/orders/:id/status", handlers.UpdateOrderStatus)

			// Admin only
			admin := api.Group("/").Use(middleware.AdminOnly())
			{
				admin.POST("/menus", handlers.CreateMenu)
				admin.DELETE("/menus/:id", handlers.DeleteMenu)
				admin.PATCH("/menus/:id", handlers.UpdateMenu)
			}
		}
	}

	r.Run(":8000")
}
