package dto

import "time"

type UpsertCarStockRequest struct {
	ServiceCenterID int64 `json:"serviceCenterId" validate:"required,min=1"`
	CarID           int64 `json:"carId" validate:"required,min=1"`
	Quantity        int32 `json:"quantity" validate:"required,min=0"`
}

type CarStockResponse struct {
	ID              int64     `json:"id"`
	ServiceCenterID int64     `json:"serviceCenterId"`
	CarID           int64     `json:"carId"`
	Quantity        int32     `json:"quantity"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type CarStockExcelExtractionData struct {
	Car           CarInformation         `json:"car"`
	ExtractedData []CarStockExtractedData `json:"extractedData"`
}

type CarStockExtractedData struct {
	Quantity           int64       `json:"quantity"`
	QuantityExcelError *ExcelError `json:"quantityExcelError"`
}
