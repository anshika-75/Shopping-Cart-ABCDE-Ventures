package models

import "gorm.io/gorm"

type Cart struct {
	gorm.Model
	UserID uint
	Items  []CartItem
}

type CartItem struct {
	gorm.Model
	CartID uint
	ItemID uint
	Item   Item `gorm:"foreignKey:ItemID"`
}
