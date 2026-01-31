package dto

import "time"

type UpsertSparePartStockRequest struct {
	ServiceCenterID int64 `json:"serviceCenterId" validate:"required,min=1"`
	SparePartID     int64 `json:"sparePartId" validate:"required,min=1"`
	Quantity        int32 `json:"quantity" validate:"required,min=0"`
}

type SparePartStockResponse struct {
	ID              int64     `json:"id"`
	ServiceCenterID int64     `json:"serviceCenterId"`
	SparePartID     int64     `json:"sparePartId"`
	Quantity        int32     `json:"quantity"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
