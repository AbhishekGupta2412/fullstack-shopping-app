package models

import "time"

// Cart schema - A user has one cart
type Cart struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    UserID    uint      `gorm:"unique;not null" json:"user_id"`
    User      User      `gorm:"foreignKey:UserID"`
    Items     []Item    `gorm:"many2many:cart_items;" json:"items"`
    CreatedAt time.Time `json:"created_at"`
}