package dto

type ExcelError struct {
	Cell         string `json:"cell"`
	Value        string `json:"value"`
	ErrorMessage string `json:"errorMessage"`
}
