package repository

import (
	"cafe/internal/models"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MenuRepository interface {
	CreateMenu(ctx context.Context, menu *models.Menu, branchIDs []uuid.UUID, stock int) error
	UpdateMenu(ctx context.Context, menuID uuid.UUID, menu *models.Menu) error
	UpdateBranchMenu(ctx context.Context, branchID uuid.UUID, menuID uuid.UUID, branchMenu *models.BranchMenu) error
}

type MenuRepositoryImpl struct {
	db *gorm.DB
}

func NewMenuRepositoryImpl(db *gorm.DB) MenuRepository {
	return &MenuRepositoryImpl{
		db: db,
	}
}

// ADD
// 1. use transaction
// 2. count category to check if its exist
// 3. determine menu type (parent)
// 4. create menu (parent) but exclude the particular columns
// 5. create specific menu (child) using polymorphism
// 6. create branch_menu using loop and bulk
func (r *MenuRepositoryImpl) CreateMenu(ctx context.Context, menu *models.Menu, branchIDs []uuid.UUID, stock int) error {
	// 1
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// 2
		var categoryCount int64
		err := tx.Model(&models.Category{}).
			Where("id = ?", menu.CategoryID).
			Count(&categoryCount).Error

		if err != nil {
			return err
		}

		if categoryCount == 0 {
			return errors.New("category not found")
		}

		// 3
		if menu.CoffeeMenu != nil {
			menu.MenuType = models.MenuTypeCoffee
		} else if menu.FoodMenu != nil {
			menu.MenuType = models.MenuTypeFood
		} else if menu.SnackMenu != nil {
			menu.MenuType = models.MenuTypeSnack
		} else {
			return errors.New("menu type required")
		}

		// 4
		err = tx.Omit("BranchMenus", "CoffeeMenu", "FoodMenu", "SnackMenu").Create(menu).Error
		if err != nil {
			return err
		}

		// 5
		switch menu.MenuType {
		case models.MenuTypeCoffee:
			menu.CoffeeMenu.MenuID = menu.ID
			err = tx.Create(menu.CoffeeMenu).Error
		case models.MenuTypeFood:
			menu.FoodMenu.MenuID = menu.ID
			err = tx.Create(menu.FoodMenu).Error
		case models.MenuTypeSnack:
			menu.SnackMenu.MenuID = menu.ID
			err = tx.Create(menu.SnackMenu).Error
		}

		if err != nil {
			return err
		}

		// 6
		if len(branchIDs) > 0 {
			var branchMenus []models.BranchMenu

			defaultAvailable := true

			for i := 0; i < len(branchIDs); i++ {
				branchMenus = append(branchMenus, models.BranchMenu{
					BranchID:      branchIDs[i],
					MenuID:        menu.ID,
					PriceOverride: nil,
					Stock:         &stock,
					IsAvailable:   &defaultAvailable,
				})
			}

			err = tx.Create(&branchMenus).Error
			if err != nil {
				return err
			}

			menu.BranchMenus = branchMenus
		}

		return nil
	})
}

// UPDATE MENU
// 1. use transaction
// 2. check menu exists and get existing data category_id, menu_type
// 3. validate category if changed, check if exist
// 4. update generic menu fields (exclude menu_type)
//   - check field one by one (category_id, name, description, price, image_url)
//
// 5. update specific menu based on existing.MenuType
//   - if existing.MenuType == model.MenuTypeCoffee
//     check if changed, and check field one by one
//   - if existing.MenuType == model.MenuTypeSnack
//     check if changed, and check field one by one
//   - if existing.MenuType == model.MenuTypeFood
//     check if changed, and check field one by one
//
// NOTE: It's highly recommended to use a map for updates because it is more flexible.
func (r *MenuRepositoryImpl) UpdateMenu(ctx context.Context, menuID uuid.UUID, menu *models.Menu) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 2
		var existingMenu models.Menu
		err := tx.Select("category_id", "menu_type").
			Where("id = ?", menuID).
			First(&existingMenu).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("menu not found")
			}
			return err
		}

		// 3
		if menu.CategoryID != uuid.Nil && existingMenu.CategoryID != menu.CategoryID {
			var categoryCount int64
			err = tx.Model(&models.Category{}).
				Where("id = ?", menu.CategoryID).
				Count(&categoryCount).Error
			if err != nil {
				if categoryCount == 0 || errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("category not found")
				}
				return err
			}
		}

		// 4
		menuUpdates := r.toUpdateMenuMap(menu)
		if len(menuUpdates) > 0 {
			err = tx.Model(&models.Menu{}).
				Where("id = ?", menuID).
				Updates(menuUpdates).Error
			if err != nil {
				return err
			}
		}

		// 5
		switch existingMenu.MenuType {
		case models.MenuTypeCoffee:
			if menu.CoffeeMenu == nil {
				return nil
			}
			coffeeUpdates := r.toUpdateMenuCoffee(menu)
			if len(coffeeUpdates) > 0 {
				err = tx.Model(&models.CoffeeMenu{}).
					Where("menu_id = ?", menuID).
					Updates(coffeeUpdates).Error
				if err != nil {
					return err
				}
			}
		case models.MenuTypeFood:
			if menu.FoodMenu == nil {
				return nil
			}

			foodUpdates := r.toUpdateMenuFood(menu)
			if len(foodUpdates) > 0 {
				err = tx.Model(&models.FoodMenu{}).
					Where("menu_id = ?", menuID).
					Updates(foodUpdates).Error
				if err != nil {
					return err
				}
			}
		case models.MenuTypeSnack:
			if menu.SnackMenu == nil {
				return nil
			}

			snackUpdates := r.toUpdateMenuSnack(menu)
			if len(snackUpdates) > 0 {
				err = tx.Model(&models.SnackMenu{}).
					Where("menu_id = ?", menuID).
					Updates(snackUpdates).Error
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// UPDATE BRANCH MENU
// 1. check field one by one
// 2. update
func (r *MenuRepositoryImpl) UpdateBranchMenu(ctx context.Context, branchID uuid.UUID, menuID uuid.UUID, branchMenu *models.BranchMenu) error {
	updates := make(map[string]interface{})

	if branchMenu.PriceOverride != nil {
		updates["price_override"] = *branchMenu.PriceOverride
	}

	if branchMenu.Stock != nil {
		updates["stock"] = *branchMenu.Stock
	}

	if branchMenu.IsAvailable != nil {
		updates["is_available"] = *branchMenu.IsAvailable
	}

	result := r.db.WithContext(ctx).Model(&models.BranchMenu{}).
		Where("branch_id = ? AND menu_id = ?", branchID, menuID).
		Updates(updates)
	if result.Error != nil {
		if result.RowsAffected == 0 {
			return errors.New("branch menu not found")
		}
		return result.Error
	}

	return nil

}

// HELPER
func (r *MenuRepositoryImpl) toUpdateMenuMap(menu *models.Menu) map[string]interface{} {
	updates := make(map[string]interface{})

	if menu.CategoryID != uuid.Nil {
		updates["category_id"] = menu.CategoryID
	}
	if menu.Name != "" {
		updates["name"] = menu.Name
	}
	if menu.Description != "" {
		updates["description"] = menu.Description
	}
	if menu.Price != nil {
		updates["price"] = menu.Price
	}
	if menu.ImageURL != "" {
		updates["image_url"] = menu.ImageURL
	}

	if menu.IsAvailable != nil {
		updates["is_available"] = *menu.IsAvailable
	}

	return updates
}

func (r *MenuRepositoryImpl) toUpdateMenuCoffee(menu *models.Menu) map[string]interface{} {
	updates := make(map[string]interface{})
	if menu.CoffeeMenu.Size != "" {
		updates["size"] = menu.CoffeeMenu.Size
	}
	if menu.CoffeeMenu.CaffeineLevel != "" {
		updates["caffeine_level"] = menu.CoffeeMenu.CaffeineLevel
	}
	if menu.CoffeeMenu.CoffeeType != "" {
		updates["coffee_type"] = menu.CoffeeMenu.CoffeeType
	}
	if menu.CoffeeMenu.IsHot != nil {
		updates["is_hot"] = *menu.CoffeeMenu.IsHot
	}

	return updates
}

func (r *MenuRepositoryImpl) toUpdateMenuFood(menu *models.Menu) map[string]interface{} {
	updates := make(map[string]interface{})

	if menu.FoodMenu.SpiceLevel != "" {
		updates["spice_level"] = menu.FoodMenu.SpiceLevel
	}
	if menu.FoodMenu.FoodType != "" {
		updates["food_type"] = menu.FoodMenu.FoodType
	}
	if menu.FoodMenu.CuisineType != "" {
		updates["cuisine_type"] = menu.FoodMenu.CuisineType
	}
	if menu.FoodMenu.IsVeg != nil {
		updates["is_veg"] = *menu.FoodMenu.IsVeg
	}

	return updates

}

func (r *MenuRepositoryImpl) toUpdateMenuSnack(menu *models.Menu) map[string]interface{} {
	updates := make(map[string]interface{})

	if menu.SnackMenu.SpicyLevel != "" {
		updates["spicy_level"] = menu.SnackMenu.SpicyLevel
	}
	if menu.SnackMenu.SnackType != "" {
		updates["snack_type"] = menu.SnackMenu.SnackType
	}
	if menu.SnackMenu.IsGlutenFree != nil {
		updates["is_gluten_free"] = *menu.SnackMenu.IsGlutenFree
	}

	return updates
}
