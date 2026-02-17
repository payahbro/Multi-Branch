package models

import (
	"time"

	"github.com/google/uuid"
)

type BranchUser struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BranchID  uuid.UUID `gorm:"type:uuid;not null"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Role      string    `gorm:"type:varchar(50);default:'ADMIN'"` // Sesuai note lo
	IsActive  bool      `gorm:"default:true"`
	CreatedAt time.Time

	// Belongs To
	Branch Branch `gorm:"foreignKey:BranchID"`
	User   User   `gorm:"foreignKey:UserID"`
}
