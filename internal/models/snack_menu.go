package models

import "github.com/google/uuid"

type SnackMenu struct {
	MenuID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	SpicyLevel   string    `gorm:"size:50"`
	SnackType    string    `gorm:"size:100"`
	IsGlutenFree *bool     `gorm:"default:false"`
}
