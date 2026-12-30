package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"strconv"
)

type Menu struct {
	ID			int		`json:"id"`
	Nama		string	`json:"nama"`
	Harga		int		`json:"harga"`
	Kategori	string	`json:"kategori"`
}

type APIResponse struct {
	Status 		string	`json:"status"`
	Message 	string	`json:"message"`
	Data 		any 	`json:"data,omitempty"`
}

var menus = []Menu {
	{
		ID: 		1,
		Nama: 		"Pizza",
		Harga: 		139000,
		Kategori: 	"Makanan",
	},
	{
		ID: 		2,
		Nama: 		"Smoothie",
		Harga: 		27000,
		Kategori: 	"Minuman",
	},
	{
		ID: 		3,
		Nama: 		"French Fries",
		Harga: 		21000,
		Kategori: 	"Makanan",
	},
}

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H {
			"status": "ok",
			"message": "Cafe POS API siap melayani!",
		})
	})

	r.GET("/menus", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Status: "ok",
			Message: "berhasil",
			Data: menus,
		})
	})

	r.GET("/menu/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse {
				Status: "error",
				Message: "id harus berupa int",
			})

			return
		}

		for _, i := range menus {
			if i.ID == id {
				c.JSON(http.StatusOK, APIResponse {
					Status: "ok",
					Message: "menu berhasil diperoleh",
					Data: i,
				})
				return
			}
		}

		c.JSON(http.StatusNotFound, APIResponse {
			Status: "error",
			Message: "menu tidak ditemukan",
		})
	})

	r.POST("/menus", func(c *gin.Context) {
		var menuBaru Menu

		err := c.ShouldBindJSON(&menuBaru)

		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse {
				Status: "error",
				Message: err.Error(),
			})

			return
		}

		menus = append(menus, menuBaru)

		c.JSON(http.StatusOK, APIResponse {
			Status: "ok",
			Message: "menu berhasil dibuat",
			Data: menuBaru,
		})
	})

	r.DELETE("/menu/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse {
				Status: "error",
				Message: "id harus berupa int",
			})
			return
		}

		for i, j := range menus {
			if j.ID == id {
				deletedMenu := j
				menus = append(menus[:i], menus[i+1:]...)
				c.JSON(http.StatusOK, APIResponse {
					Status: "ok",
					Message: "menu berhasil dihapus",
					Data: deletedMenu,
				})
				return
			}
		}

		c.JSON(http.StatusNotFound, APIResponse {
			Status: "error",
			Message: "menu tidak ditemukan",
		})
	})

	r.Run(":8000")
}