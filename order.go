package models

import (
	"time"
)

type Order struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	User      User      `json:"-" gorm:"foreignKey:UserID"` // Optional preload
	Items     []Item    `json:"items" gorm:"many2many:order_items;"`
	CreatedAt time.Time `json:"created_at"`
}
