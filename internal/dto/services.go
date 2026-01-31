package dto

import "time"

type CreateServiceRequest struct {
	BrandID int64  `json:"brandId" validate:"required,min=1"`
	Name    string `json:"name" validate:"required"`
}

type UpdateServiceRequest struct {
	ID      int64   `json:"id" validate:"required,min=1"`
	BrandID *int64  `json:"brandId,omitempty" validate:"omitempty,min=1"`
	Name    *string `json:"name,omitempty"`
}

type ServiceResponse struct {
	ID      int64 `json:"id"`
	BrandID int64 `json:"brandId"`
	ServiceInformation
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ServiceInformation struct {
	Name string `json:"name"`
}
