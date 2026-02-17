package handler

import (
	"cafe/internal/dto/request"
	"cafe/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MenuHandler struct {
	MenuService service.MenuService
}

func NewMenuHandler(menuService service.MenuService) *MenuHandler {
	return &MenuHandler{
		MenuService: menuService,
	}
}

// 1. get user branch
// 2. binding json
// 3. call service
// 4. return
func (m *MenuHandler) CreateFood(c *gin.Context) {
	// 1
	adminBranchID, exist := c.Get("branch")
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "branch does not exist"})
		return
	}

	// 2
	req := request.CreateFoodRequest{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.BranchIDs = []uuid.UUID{adminBranchID.(uuid.UUID)}

	// 3
	ctx := c.Request.Context()
	resp, err := m.MenuService.CreateFood(ctx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 4
	c.JSON(http.StatusOK, resp)

}

func (m *MenuHandler) UpdateMenu(c *gin.Context) {
	// get branchID
	_, exist := c.Get("branch")
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "branch does not exist"})
	}

	// get menuID
	menuIDStr := c.Param("menu_id")
	menuID, err := uuid.Parse(menuIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid menu_id"})
		return
	}

	req := request.UpdateMenuRequest{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	ctx := c.Request.Context()
	resp, err := m.MenuService.UpdateMenu(ctx, menuID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, resp)
}

func (m *MenuHandler) UpdateBranchMenu(c *gin.Context) {
	// get branchID
	adminBranchIDStr, exist := c.Get("branch")
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "branch does not exist"})
	}
	adminBranchID, ok := adminBranchIDStr.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid branch_id"})
	}

	// get menuID
	menuIDStr := c.Param("menu_id")
	menuID, err := uuid.Parse(menuIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid menu_id"})
		return
	}

	req := request.UpdateBranchMenuRequest{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	ctx := c.Request.Context()
	resp, err := m.MenuService.UpdateBranchMenu(ctx, adminBranchID, menuID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, resp)
}
