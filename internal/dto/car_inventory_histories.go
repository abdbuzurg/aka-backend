package dto

import "time"

type CreateCarInventoryHistoryRequest struct {
	ServiceCenterID int64     `json:"serviceCenterId" validate:"required,min=1"`
	CarID           int64     `json:"carId" validate:"required,min=1"`
	Date            time.Time `json:"date" validate:"required"`
	Quantity        int32     `json:"quantity" validate:"required,min=0"`
	Action          string    `json:"action" validate:"required"`
}

type UpdateCarInventoryHistoryRequest struct {
	ID              int64      `json:"id" validate:"required,min=1"`
	ServiceCenterID *int64     `json:"serviceCenterId,omitempty" validate:"omitempty,min=1"`
	CarID           *int64     `json:"carId,omitempty" validate:"omitempty,min=1"`
	Date            *time.Time `json:"date,omitempty"`
	Quantity        *int32     `json:"quantity,omitempty" validate:"omitempty,min=0"`
	Action          *string    `json:"action,omitempty"`
}

type CarInventoryHistoryResponse struct {
	ID              int64     `json:"id"`
	ServiceCenterID int64     `json:"serviceCenterId"`
	CarID           int64     `json:"carId"`
	Date            time.Time `json:"date"`
	Quantity        int32     `json:"quantity"`
	Action          string    `json:"action"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type CarInventoryHistoryExcelExtractionData struct {
	Car           CarInformation                    `json:"car"`
	ExtractedData []CarInventoryHistoryExtractedData `json:"extractedData"`
}

type CarInventoryHistoryExtractedData struct {
	Quantity           int64       `json:"quantity"`
	QuantityExcelError *ExcelError `json:"quantityExcelError"`

	Date      string      `json:"date"`
	DateError *ExcelError `json:"dateExcelError"`

	Operation      string      `json:"operation"`
	OperationError *ExcelError `json:"operationError"`
}
