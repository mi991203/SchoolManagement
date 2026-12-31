package model

import "time"

// Base holds server-managed storage fields shared by the three resources.
type Base struct {
	ID        uint64 `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
