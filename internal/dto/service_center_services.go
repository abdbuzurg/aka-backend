package dto

import "time"

type CreateServiceBindingToServiceCenterRequest struct {
	ServiceCenterID int64 `json:"serviceCenterId" validate:"required,min=1"`
	ServiceID       int64 `json:"serviceId" validate:"required,min=1"`
	BrandID         int64 `json:"brandId" validate:"required,min=1"`
}

type ServiceCenterServiceResponse struct {
	ID              int64     `json:"id"`
	ServiceCenterID int64     `json:"serviceCenterId"`
	ServiceID       int64     `json:"serviceId"`
	BrandID         int64     `json:"brandId"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
