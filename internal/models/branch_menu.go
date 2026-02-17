package models

import (
	"time"

	"github.com/google/uuid"
)

type BranchMenu struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	BranchID      uuid.UUID `gorm:"type:uuid;not null"`
	MenuID        uuid.UUID `gorm:"type:uuid;not null"`
	Menu          Menu      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	PriceOverride *float64  `gorm:"type:decimal(10,2)"` // Pointer biar bisa NULL (artinya ikut base price)
	Stock         *int      `gorm:"default:0"`
	IsAvailable   *bool     `gorm:"default:true"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
