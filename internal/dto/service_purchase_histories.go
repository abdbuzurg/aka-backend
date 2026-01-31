package dto

import "time"

type CreateServicePurchaseHistoryRequest struct {
	ServiceCenterID int64     `json:"serviceCenterId" validate:"required,min=1"`
	ServiceID       int64     `json:"serviceId" validate:"required,min=1"`
	Date            time.Time `json:"date" validate:"required"`
	Quantity        int32     `json:"quantity" validate:"required,min=0"`
	MinutesSpent    *int32    `json:"minutesSpent,omitempty" validate:"omitempty,min=0"`
}

type UpdateServicePurchaseHistoryRequest struct {
	ID              int64      `json:"id" validate:"required,min=1"`
	ServiceCenterID *int64     `json:"serviceCenterId,omitempty" validate:"omitempty,min=1"`
	ServiceID       *int64     `json:"serviceId,omitempty" validate:"omitempty,min=1"`
	Date            *time.Time `json:"date,omitempty"`
	Quantity        *int32     `json:"quantity,omitempty" validate:"omitempty,min=0"`
	MinutesSpent    *int32     `json:"minutesSpent,omitempty" validate:"omitempty,min=0"`
}

type ServicePurchaseHistoryResponse struct {
	ID              int64     `json:"id"`
	ServiceCenterID int64     `json:"serviceCenterId"`
	ServiceID       int64     `json:"serviceId"`
	Date            time.Time `json:"date"`
	Quantity        int32     `json:"quantity"`
	MinutesSpent    int32     `json:"minutesSpent"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type ServicePurchaseHistoryExcelExtractionData struct {
	Service       ServiceInformation                    `json:"service"`
	ExtractedData []ServicePurchaseHistoryExtractedData `json:"extractedData"`
}

type ServicePurchaseHistoryExtractedData struct {
	Date      string      `json:"date"`
	DateError *ExcelError `json:"dateError"`

	MinutesSpent      int64       `json:"minutesSpent"`
	MinutesSpentError *ExcelError `json:"minutesSpentError"`

	Quantity      int64       `json:"quantity"`
	QuantityError *ExcelError `json:"quantityError"`
}
