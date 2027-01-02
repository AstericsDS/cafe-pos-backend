package models

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Order struct {
	ID				string			`json:"id" gorm:"primaryKey;type:char(36)"`
	CustomerName	string			`json:"customer_name"`
	TotalPrice		int				`json:"total_price"`
	Status			string			`json:"status" gorm:"default:pending"`
	Items			[]OrderItem		`json:"order_item" gorm:"foreignKey:OrderID"`
	CreatedAt		time.Time		`json:"created_at"`
}

type OrderItem struct {
	ID				string			`json:"id" gorm:"primaryKey;type:char(36)"`
	OrderID			string			`json:"order_id" gorm:"type:char(36);index"`
	MenuID			string			`json:"menu_id" gorm:"type:char(36);index"`

	// Order Item Snapshot
	MenuName		string			`json:"menu_name"`
	Quantity		int				`json:"quantity"`
	Price			int				`json:"price"`
}

type CreateOrderItemInput struct {
	MenuID			string			`json:"menu_id" binding:"required"`
	Quantity		int				`json:"quantity" binding:"required,gt=0"`
}

type CreateOrderInput struct {
	CustomerName	string					`json:"customer_name" binding:"required"`
	Items			[]CreateOrderItemInput	`json:"items" binding:"required,min=1,dive"`
}

type UpdateOrderStatusInput struct {
	Status			string			`json:"status" binding:"required,oneof=pending processing completed cancelled"`
}

func (o* Order) BeforeCreate (tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = uuid.NewString()
	}
	return nil
}

func (oi* OrderItem) BeforeCreate (tx *gorm.DB) error {
	if oi.ID == "" {
		oi.ID = uuid.NewString()
	}
	return nil
}