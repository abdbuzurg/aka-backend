package dto

import "time"

type CreateStaffRequest struct {
	ServiceCenterID int64      `json:"serviceCenterId" validate:"required,min=1"`
	Name            string     `json:"name" validate:"required"`
	Position        *string    `json:"position,omitempty"`
	HireDate        *time.Time `json:"hireDate,omitempty"`
	FireDate        *time.Time `json:"fireDate,omitempty"`
}

type UpdateStaffRequest struct {
	ID              int64      `json:"id" validate:"required,min=1"`
	ServiceCenterID *int64     `json:"serviceCenterId,omitempty" validate:"omitempty,min=1"`
	Name            *string    `json:"name,omitempty"`
	Position        *string    `json:"position,omitempty"`
	HireDate        *time.Time `json:"hireDate,omitempty"`
	FireDate        *time.Time `json:"fireDate,omitempty"`
}

type StaffResponse struct {
	ID              int64      `json:"id"`
	ServiceCenterID int64      `json:"serviceCenterId"`
	Name            string     `json:"name"`
	Position        *string    `json:"position"`
	HireDate        *time.Time `json:"hireDate"`
	FireDate        *time.Time `json:"fireDate"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type StaffExcelExtractionData struct {
	ExtractedData []StaffExtractedData `json:"extractedData"`
}

type StaffExtractedData struct {
	FullName      string      `json:"fullName"`
	FullNameError *ExcelError `json:"fullNameExcelError"`

	Position      string      `json:"position"`
	PositionError *ExcelError `json:"positionError"`

	HireDate      string      `json:"hireDate"`
	HireDateError *ExcelError `json:"hireDateError"`

	FireDate      string      `json:"fireDate"`
	FireDateError *ExcelError `json:"fireDateError"`
}
