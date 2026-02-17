package response

import "github.com/google/uuid"

type MenuResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	ImageURL    string    `json:"image_url"`
	Category    uuid.UUID `json:"category"`
	IsAvailable bool      `json:"is_available"`

	CoffeeDetail *CoffeeDetailResponse `json:"coffee_detail,omitempty"`
	FoodDetail   *FoodDetailResponse   `json:"food_detail,omitempty"`
	SnackDetail  *SnackDetailResponse  `json:"snack_detail,omitempty"`

	Branches []BranchAvailabilityResponse `json:"branches"`
}

type CoffeeDetailResponse struct {
	Size          string `json:"size"`
	CaffeineLevel string `json:"caffeine_level"`
	IsHot         bool   `json:"is_hot"`
	CoffeeType    string `json:"coffee_type"`
}

type FoodDetailResponse struct {
	SpiceLevel  string `json:"spice_level"`
	IsVeg       bool   `json:"is_veg"`
	FoodType    string `json:"food_type"`
	CuisineType string `json:"cuisine_type"`
}

type SnackDetailResponse struct {
	SpicyLevel   string `json:"spicy_level"`
	SnackType    string `json:"snack_type"`
	IsGlutenFree bool   `json:"is_gluten_free"`
}

type BranchAvailabilityResponse struct {
	BranchID      uuid.UUID `json:"branch_id"`
	PriceOverride *float64  `json:"price_override"`
	Stock         int       `json:"stock"`
	IsAvailable   bool      `json:"is_available"`
}
