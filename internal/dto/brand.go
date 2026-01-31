package dto

import "time"

type CreateBrandRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdateBrandRequest struct {
	ID   int64   `json:"id" validate:"required,min=1"`
	Name *string `json:"name" validate:"omitempty"`
}

type BrandResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
