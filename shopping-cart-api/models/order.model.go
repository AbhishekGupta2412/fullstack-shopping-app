package models

import "time"

// Order schema
type Order struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    UserID    uint      `gorm:"not null" json:"user_id"`
    User      User      `gorm:"foreignKey:UserID"`
    Items     []Item    `gorm:"many2many:order_items;" json:"items"`
    CreatedAt time.Time `json:"created_at"`
}