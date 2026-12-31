package handlers

import (
	"cafe-pos-backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var menus = []models.Menu{
	{
		ID:       1,
		Name:     "Pizza",
		Price:    139000,
		Category: "Food",
	},
	{
		ID:       2,
		Name:     "Smoothie",
		Price:    27000,
		Category: "Drink",
	},
	{
		ID:       3,
		Name:     "French Fries",
		Price:    21000,
		Category: "Food",
	},
}

func GetMenus(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "menus retrieved successfully",
		Data:    menus,
	})
}

func GetMenuByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "id must be an integer",
		})
		return
	}

	for _, menu := range menus {
		if menu.ID == id {
			c.JSON(http.StatusOK, models.APIResponse{
				Status:  "ok",
				Message: "menu retrieved successfully",
				Data:    menu,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, models.APIResponse{
		Status:  "error",
		Message: "menu not found",
	})
}

func CreateMenu(c *gin.Context) {
	var newMenu models.Menu

	err := c.ShouldBindJSON(&newMenu)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	menus = append(menus, newMenu)

	c.JSON(http.StatusCreated, models.APIResponse{
		Status:  "ok",
		Message: "menu created successfully",
		Data:    newMenu,
	})
}

func UpdateMenu(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "id must be an integer",
		})
		return
	}

	var updatedMenu models.Menu

	err = c.ShouldBindJSON(&updatedMenu)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	for i, menu := range menus {
		if menu.ID == id {
			updatedMenu.ID = id
			menus[i] = updatedMenu
			c.JSON(http.StatusOK, models.APIResponse{
				Status:  "ok",
				Message: "menu updated successfully",
				Data:    updatedMenu,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, models.APIResponse{
		Status:  "error",
		Message: "menu not found",
	})
}

func DeleteMenu(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "id must be an integer",
		})
		return
	}

	for i, menu := range menus {
		if menu.ID == id {
			deletedMenu := menu
			menus = append(menus[:i], menus[i+1:]...)
			c.JSON(http.StatusOK, models.APIResponse{
				Status:  "ok",
				Message: "menu deleted successfully",
				Data:    deletedMenu,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, models.APIResponse{
		Status:  "error",
		Message: "menu not found",
	})
}
