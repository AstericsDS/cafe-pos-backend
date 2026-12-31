package main

import (
	"cafe-pos-backend/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/menus", handlers.GetMenus)
	r.GET("/menus/:id", handlers.GetMenuByID)
	r.POST("/menus", handlers.CreateMenu)
	r.DELETE("/menus/:id", handlers.DeleteMenu)
	r.PATCH("/menus/:id", handlers.UpdateMenu)

	r.Run(":8000")
}