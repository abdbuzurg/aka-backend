package dto

import "time"

type CreateSparePartRequest struct {
	BrandID int64  `json:"brandId" validate:"required,min=1"`
	Name    string `json:"name" validate:"required"`
}

type UpdateSparePartRequest struct {
	ID      int64   `json:"id" validate:"required,min=1"`
	BrandID *int64  `json:"brandId,omitempty" validate:"omitempty,min=1"`
	Name    *string `json:"name,omitempty"`
}

type SparePartResponse struct {
	ID      int64 `json:"id"`
	BrandID int64 `json:"brandId"`
	SparePartInformation
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type SparePartInformation struct {
	Name string `json:"name"`
}
