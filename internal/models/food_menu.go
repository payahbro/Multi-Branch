package models

import "github.com/google/uuid"

type FoodMenu struct {
	MenuID      uuid.UUID `gorm:"type:uuid;primaryKey"` // PK sekaligus FK
	SpiceLevel  string    `gorm:"size:50"`
	IsVeg       *bool     `gorm:"default:false"`
	FoodType    string    `gorm:"size:100"` // e.g., "Soup", "Rice"
	CuisineType string    `gorm:"size:100"` // e.g., "Western", "Indonesian"
}
