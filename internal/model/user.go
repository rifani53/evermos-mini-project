package model

import (
    "github.com/google/uuid"
    "time"
)

type User struct {
    ID        uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    Name      string     `gorm:"type:varchar(255);not null" json:"name"`
    Email     string     `gorm:"type:varchar(255);unique;not null" json:"email"`
    Phone     string     `gorm:"type:varchar(20);unique;not null" json:"phone"`
    Password  string     `gorm:"type:text;not null" json:"-"`           
    Role      string     `gorm:"type:varchar(50);default:user" json:"role"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
}
