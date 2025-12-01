package model

import (
    "github.com/google/uuid"
    "time"
)

type Product struct {
    ID          uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    Name        string    `gorm:"not null" json:"name"`
    Description string    `json:"description"`
    Price       float64   `gorm:"not null" json:"price"`
    Stock       int       `gorm:"not null" json:"stock"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
	