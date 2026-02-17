package models

import (
	"time"

	"github.com/google/uuid"
)

type MenuType string

const (
	MenuTypeCoffee MenuType = "COFFEE"
	MenuTypeFood   MenuType = "FOOD"
	MenuTypeSnack  MenuType = "SNACK"
)

type Menu struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	CategoryID  uuid.UUID `gorm:"type:uuid;not null"`
	Category    Category  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Name        string    `gorm:"size:255;not null"`
	Description string    `gorm:"type:text"`
	Price       *float64   `gorm:"type:decimal(10,2);not null"`
	ImageURL    string    `gorm:"size:255"`
	IsAvailable *bool     `gorm:"default:true"`
	MenuType    MenuType  `gorm:"size:20;not null"`

	CoffeeMenu *CoffeeMenu `gorm:"foreignKey:MenuID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	FoodMenu   *FoodMenu   `gorm:"foreignKey:MenuID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	SnackMenu  *SnackMenu  `gorm:"foreignKey:MenuID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	BranchMenus []BranchMenu `gorm:"foreignKey:MenuID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
