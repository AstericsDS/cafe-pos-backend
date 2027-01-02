package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Menu struct {
	ID       	string 	`json:"id" gorm:"primaryKey;type:char(36)"`
	Name     	string 	`json:"name" binding:"required"`
	Price    	int    	`json:"price" binding:"required"`
	Category 	string 	`json:"category" binding:"required"`
	Stock		int		`json:"stock" binding:"gte=0"`
}

type UpdateMenuInput struct {
	Name     	string 	`json:"name"`
	Price    	int    	`json:"price"`
	Category 	string 	`json:"category"`
	Stock		*int	`json:"stock" binding:"gte=0,omitempty"`
}

type APIResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (m *Menu) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}

	return nil
}