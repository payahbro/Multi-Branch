package request

import "github.com/google/uuid"

// PATCH style: all, optional (pointer) for partial update
type UpdateMenuRequest struct {
	CategoryID  *uuid.UUID `json:"category_id,omitempty" binding:"omitempty,uuid"`
	Name        *string    `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	Price       *float64   `json:"price,omitempty" binding:"omitempty,gte=0"`
	ImageURL    *string    `json:"image_url,omitempty"`
	IsAvailable *bool      `json:"is_available,omitempty"`

	CoffeeDetail *UpdateCoffeeDetailRequest `json:"coffee_detail,omitempty"`
	FoodDetail   *UpdateFoodDetailRequest   `json:"food_detail,omitempty"`
	SnackDetail  *UpdateSnackDetailRequest  `json:"snack_detail,omitempty"`
}

type UpdateCoffeeDetailRequest struct {
	Size          *string `json:"size,omitempty"`
	CaffeineLevel *string `json:"caffeine_level,omitempty"`
	IsHot         *bool   `json:"is_hot,omitempty"`
	CoffeeType    *string `json:"coffee_type,omitempty"`
}

type UpdateFoodDetailRequest struct {
	SpiceLevel  *string `json:"spice_level,omitempty"`
	IsVeg       *bool   `json:"is_veg,omitempty"`
	FoodType    *string `json:"food_type,omitempty"`
	CuisineType *string `json:"cuisine_type,omitempty"`
}

type UpdateSnackDetailRequest struct {
	SpicyLevel   *string `json:"spicy_level,omitempty"`
	SnackType    *string `json:"snack_type,omitempty"`
	IsGlutenFree *bool   `json:"is_gluten_free,omitempty"`
}

type UpdateBranchMenuRequest struct {
	PriceOverride *float64 `json:"price_override,omitempty"`
	Stock         *int     `json:"stock,omitempty"`
	IsAvailable   *bool    `json:"is_available,omitempty"`
}
