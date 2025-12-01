package model

import (
    "github.com/google/uuid"
    "time"
)

type Store struct {
    ID        uuid.UUID `gorm:"type:char(36);primaryKey"`
    Name      string
    UserID    uuid.UUID `gorm:"type:char(36)"`
    CreatedAt time.Time
    UpdatedAt time.Time
}
