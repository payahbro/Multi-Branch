package service

import (
	"cafe/internal/dto/request"
	"cafe/internal/dto/response"
	"cafe/internal/models"
	"cafe/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type MenuService interface {
	CreateFood(ctx context.Context, req *request.CreateFoodRequest) (*response.MenuResponse, error)
	UpdateMenu(ctx context.Context, menuID uuid.UUID, req *request.UpdateMenuRequest) (*response.UpdateMenuResponse, error)
	UpdateBranchMenu(ctx context.Context, menuID uuid.UUID, branchID uuid.UUID, req *request.UpdateBranchMenuRequest) (*response.UpdateBranchMenuResponse, error)
}

type MenuServiceImpl struct {
	MenuRepository repository.MenuRepository
}

func NewMenuServiceImpl(menuRepository repository.MenuRepository) MenuService {
	return &MenuServiceImpl{
		MenuRepository: menuRepository,
	}
}

// Create Food
// 1. mapping dto to model
// 2. create new food with branch and stock
// 3. mapping model to dto response
func (m *MenuServiceImpl) CreateFood(ctx context.Context, req *request.CreateFoodRequest) (*response.MenuResponse, error) {
	// 1
	newMenu := &models.Menu{
		Name:        req.Name,
		Description: req.Description,
		Price:       &req.Price,
		CategoryID:  req.CategoryID,
		ImageURL:    req.ImageURL,
		FoodMenu: &models.FoodMenu{
			SpiceLevel:  req.SpiceLevel,
			IsVeg:       &req.IsVeg,
			FoodType:    req.FoodType,
			CuisineType: req.CuisineType,
		},
	}

	// 2
	err := m.MenuRepository.CreateMenu(ctx, newMenu, req.BranchIDs, req.Stock)
	if err != nil {
		return nil, err
	}

	// 3
	resp := &response.MenuResponse{
		ID:          newMenu.ID,
		Name:        newMenu.Name,
		Description: newMenu.Description,
		Price:       *newMenu.Price,
		ImageURL:    newMenu.ImageURL,
		Category:    newMenu.CategoryID,
		IsAvailable: *newMenu.IsAvailable,
		FoodDetail: &response.FoodDetailResponse{
			SpiceLevel:  newMenu.FoodMenu.SpiceLevel,
			IsVeg:       *newMenu.FoodMenu.IsVeg,
			FoodType:    newMenu.FoodMenu.FoodType,
			CuisineType: newMenu.FoodMenu.CuisineType,
		},
		Branches: mapBranchMenusToResponse(newMenu.BranchMenus),
	}
	return resp, nil
}

// UPDATE
// 1. mapping dto to model
// 2. update
// 3. mapping model to dto response
func (m *MenuServiceImpl) UpdateMenu(ctx context.Context, menuID uuid.UUID, req *request.UpdateMenuRequest) (*response.UpdateMenuResponse, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	menu := &models.Menu{}

	// base
	if req.CategoryID != nil {
		menu.CategoryID = *req.CategoryID
	}
	if req.Name != nil {
		menu.Name = *req.Name
	}
	if req.Description != nil {
		menu.Description = *req.Description
	}
	if req.Price != nil {
		menu.Price = req.Price
	}
	if req.ImageURL != nil {
		menu.ImageURL = *req.ImageURL
	}
	if req.IsAvailable != nil {
		menu.IsAvailable = req.IsAvailable
	}

	// specific
	if req.CoffeeDetail != nil {
		menu.CoffeeMenu = &models.CoffeeMenu{}
		if req.CoffeeDetail.Size != nil {
			menu.CoffeeMenu.Size = *req.CoffeeDetail.Size
		}
		if req.CoffeeDetail.CaffeineLevel != nil {
			menu.CoffeeMenu.CaffeineLevel = *req.CoffeeDetail.CaffeineLevel
		}
		if req.CoffeeDetail.IsHot != nil {
			menu.CoffeeMenu.IsHot = req.CoffeeDetail.IsHot
		}
		if req.CoffeeDetail.CoffeeType != nil {
			menu.CoffeeMenu.CoffeeType = *req.CoffeeDetail.CoffeeType
		}
	}

	if req.FoodDetail != nil {
		menu.FoodMenu = &models.FoodMenu{}
		if req.FoodDetail.SpiceLevel != nil {
			menu.FoodMenu.SpiceLevel = *req.FoodDetail.SpiceLevel
		}
		if req.FoodDetail.IsVeg != nil {
			menu.FoodMenu.IsVeg = req.FoodDetail.IsVeg
		}
		if req.FoodDetail.FoodType != nil {
			menu.FoodMenu.FoodType = *req.FoodDetail.FoodType
		}
		if req.FoodDetail.CuisineType != nil {
			menu.FoodMenu.CuisineType = *req.FoodDetail.CuisineType
		}
	}

	if req.SnackDetail != nil {
		menu.SnackMenu = &models.SnackMenu{}
		if req.SnackDetail.SpicyLevel != nil {
			menu.SnackMenu.SpicyLevel = *req.SnackDetail.SpicyLevel
		}
		if req.SnackDetail.SnackType != nil {
			menu.SnackMenu.SnackType = *req.SnackDetail.SnackType
		}
		if req.SnackDetail.IsGlutenFree != nil {
			menu.SnackMenu.IsGlutenFree = req.SnackDetail.IsGlutenFree
		}
	}

	if err := m.MenuRepository.UpdateMenu(ctx, menuID, menu); err != nil {
		return nil, err
	}

	resp := &response.UpdateMenuResponse{
		ID:        menuID,
		UpdatedAt: time.Now(),
	}

	return resp, nil
}

func (m *MenuServiceImpl) UpdateBranchMenu(ctx context.Context, menuID uuid.UUID, branchID uuid.UUID, req *request.UpdateBranchMenuRequest) (*response.UpdateBranchMenuResponse, error) {
	branchMenu := &models.BranchMenu{
		BranchID: branchID,
		MenuID:   menuID,
	}

	if req.Stock != nil {
		branchMenu.Stock = req.Stock
	}
	if req.PriceOverride != nil {
		branchMenu.PriceOverride = req.PriceOverride
	}
	if req.Stock != nil {
		branchMenu.Stock = req.Stock
	}

	err := m.MenuRepository.UpdateBranchMenu(ctx, menuID, branchID, branchMenu)
	if err != nil {
		return nil, err
	}

	return &response.UpdateBranchMenuResponse{
		BranchID:  branchID,
		MenuID:    menuID,
		UpdatedAt: time.Now(),
	}, nil

}

// HELPER
func mapBranchMenusToResponse(branchMenus []models.BranchMenu) []response.BranchAvailabilityResponse {
	result := make([]response.BranchAvailabilityResponse, 0, len(branchMenus))
	for _, bm := range branchMenus {
		result = append(result, response.BranchAvailabilityResponse{
			BranchID:      bm.BranchID,
			PriceOverride: bm.PriceOverride,
			Stock:         *bm.Stock,
			IsAvailable:   *bm.IsAvailable,
		})
	}
	return result
}
