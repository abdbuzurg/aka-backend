package dto

import "time"

type CreateServiceCenterRequest struct {
	BrandID     int64  `json:"brandId" validate:"required,min=1"`
	Name        string `json:"name" validate:"required"`
	Address     string `json:"address" validate:"required"`
	PhoneNumber string `json:"phoneNumber" validate:"required"`
}

type UpdateServiceCenterRequest struct {
	ID          int64   `json:"id" validate:"required,min=1"`
	BrandID     *int64  `json:"brandId,omitempty" validate:"omitempty,min=1"`
	Name        *string `json:"name,omitempty"`
	Address     *string `json:"address,omitempty"`
	PhoneNumber *string `json:"phoneNumber,omitempty"`
}

type ServiceCenterResponse struct {
	ID          int64     `json:"id"`
	BrandID     int64     `json:"brandId"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	PhoneNumber string    `json:"phoneNumber"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
