package request

import "github.com/google/uuid"

type MenuBaseRequest struct {
	Name        string      `json:"name" binding:"required"`
	Description string      `json:"description"`
	Price       float64     `json:"price" binding:"required,gt=0"`
	CategoryID  uuid.UUID   `json:"category_id" binding:"required,uuid"`
	Stock       int         `json:"stock" binding:"required,gt=0"`
	ImageURL    string      `json:"image_url"`
	BranchIDs   []uuid.UUID `json:"branch_ids"`
}

type CreateCoffeeRequest struct {
	MenuBaseRequest        // Mewarisi field di atas
	Size            string `json:"size" binding:"required"`
	CaffeineLevel   string `json:"caffeine_level" binding:"required"`
	IsHot           bool   `json:"is_hot"`
	CoffeeType      string `json:"coffee_type" binding:"required"`
}

type CreateFoodRequest struct {
	MenuBaseRequest
	SpiceLevel  string `json:"spice_level"`
	IsVeg       bool   `json:"is_veg"`
	FoodType    string `json:"food_type" binding:"required"`
	CuisineType string `json:"cuisine_type" binding:"required"`
}

type CreateSnackRequest struct {
	MenuBaseRequest
	SpicyLevel   string `json:"spicy_level"`
	SnackType    string `json:"snack_type" binding:"required"`
	IsGlutenFree bool   `json:"is_gluten_free"`
}
