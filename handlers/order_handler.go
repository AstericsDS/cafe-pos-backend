package handlers

import (
	"cafe-pos-backend/database"
	"cafe-pos-backend/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateOrder(c *gin.Context) {
	// Step
	// 1. Siapkan input user
	// 2. Siapkan variabel Order
	// 3. Siapkan orderItems yang merupakan rincian pesanan
	// 4. Looping input.Items yang merupakan slice dari OrderItem
	// 5. Siapkan orderItems
	// 6. Lakukan transaksi

	var input models.CreateOrderInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: err.Error(),
		})
		return
	}

	var order models.Order

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var orderItems []models.OrderItem
		totalPrice := 0

		for _, item := range input.Items {
			var menu models.Menu
			
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&menu, "id = ?", item.MenuID).Error; err != nil {
				return fmt.Errorf("menu %s not found", item.MenuID)
			}

			if menu.Stock < item.Quantity {
				return fmt.Errorf("insufficient stock for %s (available: %d)", menu.Name, menu.Stock)
			}

			menu.Stock -= item.Quantity
			
			if err := tx.Save(&menu).Error; err != nil {
				return err
			}

			orderItems = append(
				orderItems,
				models.OrderItem {
					MenuID: menu.ID,
					MenuName: menu.Name,
					Quantity: item.Quantity,
					Price: menu.Price,
				},
			)
			
			totalPrice += menu.Price * item.Quantity

			order = models.Order {
				CustomerName: input.CustomerName,
				TotalPrice: totalPrice,
				Status: "pending",
				Items: orderItems,
			}

		}

		return tx.Create(&order).Error
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse {
		Status: "ok",
		Message: "order created successfully",
		Data: order,
	})
}

func GetOrders(c *gin.Context) {
	var orders []models.Order

	database.DB.Preload("Items").Find(&orders)

	c.JSON(http.StatusOK, models.APIResponse {
		Status: "ok",
		Message: "orders retrieved successfully",
		Data: orders,
	})
}

func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")

	var input models.UpdateOrderStatusInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: err.Error(),
		})
		return
	}

	var order models.Order

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&order, "id = ?", id).Error; err != nil {
			return fmt.Errorf("order not found")
		}
		
		if order.Status == "completed" || order.Status == "cancelled" {
			return fmt.Errorf("order is already %s", order.Status)
		}

		if input.Status == "cancelled" {
			for _, item := range order.Items {
				var menu models.Menu

				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&menu, "id = ?", item.MenuID).Error; err != nil {
					continue
				}

				menu.Stock += item.Quantity

				if err := tx.Save(&menu).Error; err != nil {
					return err
				}
			}
		}
		
		order.Status = input.Status
		return tx.Model(&order).Update("status", input.Status).Error
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse {
		Status: "ok",
		Message: "order status updated successfully",
		Data: order,
	})
}