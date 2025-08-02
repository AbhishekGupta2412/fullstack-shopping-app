package models

import "time"

// User schema
type User struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Username  string    `gorm:"unique;not null" json:"username"`
    Password  string    `gorm:"not null" json:"-"`
    Token     string    `json:"token,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}