package main

import (
	"cafe-pos-backend/handlers"
	"github.com/gin-gonic/gin"
	"cafe-pos-backend/database"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	database.Connect()

	r := gin.Default()

	r.GET("/menus", handlers.GetMenus)
	r.GET("/menus/:id", handlers.GetMenuByID)
	r.POST("/menus", handlers.CreateMenu)
	r.DELETE("/menus/:id", handlers.DeleteMenu)
	r.PATCH("/menus/:id", handlers.UpdateMenu)

	r.GET("/orders", handlers.GetOrders)
	r.POST("/orders", handlers.CreateOrder)
	r.PATCH("/orders/:id/status", handlers.UpdateOrderStatus)

	r.Run(":8000")
}