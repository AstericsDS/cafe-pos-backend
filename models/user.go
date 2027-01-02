package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID			string		`json:"id" gorm:"primaryKey;type:char(36)"`
	Name		string		`json:"name"`
	Email		string		`json:"email" gorm:"type:varchar(36);uniqueIndex"`
	Password	string		`json:"-"`
	Role		string		`json:"role" gorm:"default:cashier"`
	CreatedAt	time.Time	`json:"created_at"`
}

type RegisterInput struct {
	Name		string		`json:"name" binding:"required"`
	Email		string		`json:"email" binding:"required,email"`
	Password	string		`json:"password" binding:"required,min=6"`
	Role		string		`json:"role" binding:"omitempty,oneof=admin cashier"`
}

type LoginInput struct {
	Email		string		`json:"email" binding:"required,email"`
	Password	string		`json:"password" binding:"required"`
}

func (u *User) BeforeCreate (tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}