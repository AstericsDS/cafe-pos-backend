package handlers

import (
	"cafe-pos-backend/models"
	"net/http"

	"cafe-pos-backend/database"
	"github.com/gin-gonic/gin"
)

func GetMenus(c *gin.Context) {
	var menus []models.Menu
	database.DB.Find(&menus)

	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "menus retrieved successfully",
		Data:    menus,
	})
}

func GetMenuByID(c *gin.Context) {
	var menu models.Menu

	id := c.Param("id")

	if err := database.DB.First(&menu, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Status:  "error",
			Message: "menu not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "menu retrieved successfully",
		Data:    menu,
	})
}

func CreateMenu(c *gin.Context) {
	var newMenu models.Menu

	if err := c.ShouldBindJSON(&newMenu); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if err := database.DB.Create(&newMenu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Status:  "ok",
		Message: "menu created successfully",
		Data:    newMenu,
	})
}

func UpdateMenu(c *gin.Context) {
	var menu models.Menu

	id := c.Param("id")

	if err := database.DB.First(&menu, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Status:  "error",
			Message: "menu not found",
		})
		return
	}

	var updatedMenu models.UpdateMenuInput

	if err := c.ShouldBindJSON(&updatedMenu); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if err := database.DB.Model(&menu).Updates(updatedMenu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "menu successfully updated",
		Data:    menu,
	})
}

func DeleteMenu(c *gin.Context) {
	var menu models.Menu

	id := c.Param("id")

	if err := database.DB.First(&menu, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Status:  "error",
			Message: "menu not found",
		})
		return
	}

	if err := database.DB.Delete(&menu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "menu successfully deleted",
	})
}
