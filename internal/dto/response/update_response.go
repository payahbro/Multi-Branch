package response

import (
	"time"

	"github.com/google/uuid"
)

type UpdateMenuResponse struct {
	ID        uuid.UUID `json:"id"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateBranchMenuResponse struct {
	BranchID  uuid.UUID `json:"branch_id"`
	MenuID    uuid.UUID `json:"menu_id"`
	UpdatedAt time.Time `json:"updated_at"`
}
