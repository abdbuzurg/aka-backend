package dto

import "time"

type CreateCarRequest struct {
	BrandID          int64  `json:"brandId" validate:"required,min=1"`
	Name             string `json:"name" validate:"required"`
	Model            string `json:"model" validate:"required"`
	TransmissionType string `json:"transmissionType,omitempty"`
	Configuration    string `json:"configuration" validate:"required"`
	DriveType        string `json:"driveType" validate:"required"`
}

type UpdateCarRequest struct {
	ID               int64   `json:"id" validate:"required,min=1"`
	BrandID          *int64  `json:"brandId,omitempty" validate:"omitempty,min=1"`
	Name             *string `json:"name,omitempty"`
	TransmissionType *string `json:"transmissionType,omitempty"`
	Configuration    *string `json:"configuration,omitempty"`
	DriveType        *string `json:"driveType,omitempty"`
}

type CarResponse struct {
	CarInformation
	BrandID   int64     `json:"brandId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CarInformation struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Model            string `json:"model"`
	TransmissionType string `json:"transmissionType"`
	Configuration    string `json:"configuration"`
	DriveType        string `json:"driveType"`
}
