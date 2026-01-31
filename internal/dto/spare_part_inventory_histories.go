package dto

import "time"

type CreateSparePartInventoryHistoryRequest struct {
	ServiceCenterID int64     `json:"serviceCenterId" validate:"required,min=1"`
	SparePartID     int64     `json:"sparePartId" validate:"required,min=1"`
	Date            time.Time `json:"date" validate:"required"`
	Quantity        int32     `json:"quantity" validate:"required,min=0"`
	Action          string    `json:"action" validate:"required"`
}

type UpdateSparePartInventoryHistoryRequest struct {
	ID              int64      `json:"id" validate:"required,min=1"`
	ServiceCenterID *int64     `json:"serviceCenterId,omitempty" validate:"omitempty,min=1"`
	SparePartID     *int64     `json:"sparePartId,omitempty" validate:"omitempty,min=1"`
	Date            *time.Time `json:"date,omitempty"`
	Quantity        *int32     `json:"quantity,omitempty" validate:"omitempty,min=0"`
	Action          *string    `json:"action,omitempty"`
}

type SparePartInventoryHistoryResponse struct {
	ID              int64     `json:"id"`
	ServiceCenterID int64     `json:"serviceCenterId"`
	SparePartID     int64     `json:"sparePartId"`
	Date            time.Time `json:"date"`
	Quantity        int32     `json:"quantity"`
	Action          string    `json:"action"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type SparePartInventoryHistoryExcelExtractionData struct {
	SparePart     SparePartInformation                     `json:"sparePart"`
	ExtractedData []SparePartInventoryHistoryExtractedData `json:"extractedData"`
}

type SparePartInventoryHistoryExtractedData struct {
	Quantity      int64       `json:"quantity"`
	QuantityError *ExcelError `json:"quantityError"`

	Operation      string      `json:"operation"`
	OperationError *ExcelError `json:"operationError"`

	Date      string      `json:"date"`
	DateError *ExcelError `json:"dateError"`
}
