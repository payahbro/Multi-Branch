package models

import (
	"time"

	"github.com/google/uuid"
)

type Branch struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string    `gorm:"type:varchar(255);not null"`
	Address   string    `gorm:"type:string"`
	Phone     string    `gorm:"type:varchar(20)"`
	City      string    `gorm:"type:varchar(100)"`
	CreatedAt time.Time
	UpdatedAt time.Time
	// Relasi ke Junction Table
	Users       []BranchUser `gorm:"foreignKey:BranchID"`
	BranchMenus []BranchMenu `gorm:"foreignKey:BranchID"`
}
