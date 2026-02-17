package models

import "github.com/google/uuid"

type CoffeeMenu struct {
	MenuID        uuid.UUID `gorm:"type:uuid;primaryKey"` // PK sekaligus FK
	Size          string    `gorm:"size:50"`
	CaffeineLevel string    `gorm:"size:50"` // e.g., "Strong", "Medium"
	IsHot         *bool     `gorm:"default:true"`
	CoffeeType    string    `gorm:"size:100"` // e.g., "Arabica", "Robusta"
}
