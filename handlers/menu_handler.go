package handlers

import (
	"cafe-pos-backend/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

var menus = []models.Menu{
	{
		ID:       1,
		Nama:     "Pizza",
		Harga:    139000,
		Kategori: "Makanan",
	},
	{
		ID:       2,
		Nama:     "Smoothie",
		Harga:    27000,
		Kategori: "Minuman",
	},
	{
		ID:       3,
		Nama:     "French Fries",
		Harga:    21000,
		Kategori: "Makanan",
	},
}

func GetMenus(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "berhasil",
		Data:    menus,
	})
}

func GetMenuByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "id harus berupa int",
		})

		return
	}

	for _, i := range menus {
		if i.ID == id {
			c.JSON(http.StatusOK, models.APIResponse{
				Status:  "ok",
				Message: "menu berhasil diperoleh",
				Data:    i,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, models.APIResponse{
		Status:  "error",
		Message: "menu tidak ditemukan",
	})
}

func CreateMenu(c *gin.Context) {
	var menuBaru models.Menu

	err := c.ShouldBindJSON(&menuBaru)

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})

		return
	}

	menus = append(menus, menuBaru)

	c.JSON(http.StatusOK, models.APIResponse{
		Status:  "ok",
		Message: "menu berhasil dibuat",
		Data:    menuBaru,
	})
}

func UpdateMenu(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: "id harus berupa int",
		})
		return
	}

	var menuBaru models.Menu

	err = c.ShouldBindJSON(&menuBaru)

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: "bad request",
		})
		return
	}

	for i, j := range menus {
		if j.ID == id {
			menus[i] = menuBaru
			c.JSON(http.StatusOK, models.APIResponse {
				Status: "ok",
				Message: "menu berhasil diubah",
				Data: menuBaru,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, models.APIResponse {
		Status: "ok",
		Message: "menu tidak ditemukan",
	})
}

func DeleteMenu(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "id harus berupa int",
		})
		return
	}

	for i, j := range menus {
		if j.ID == id {
			deletedMenu := j
			menus = append(menus[:i], menus[i+1:]...)
			c.JSON(http.StatusOK, models.APIResponse{
				Status:  "ok",
				Message: "menu berhasil dihapus",
				Data:    deletedMenu,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, models.APIResponse{
		Status:  "error",
		Message: "menu tidak ditemukan",
	})
}
