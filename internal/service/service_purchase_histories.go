package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"aka-backend/pkg/excel_parser"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (s *Service) CreateServicePurchaseHistory(ctx context.Context, req *dto.CreateServicePurchaseHistoryRequest) (*dto.ServicePurchaseHistoryResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateServicePurchaseHistoryParams{
		ServiceCenterID: req.ServiceCenterID,
		ServiceID:       req.ServiceID,
		Date:            dateFromTime(req.Date),
		Quantity:        req.Quantity,
		MinutesSpent:    req.MinutesSpent,
	}

	createdHistory, err := s.store.CreateServicePurchaseHistory(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateServicePurchaseHistory(service) -> CreateServicePurchaseHistory(repo) params %v: %w", createArgs, err))
	}

	minutesSpent := int32(0)
	if createdHistory.MinutesSpent != nil {
		minutesSpent = *createdHistory.MinutesSpent
	}

	return &dto.ServicePurchaseHistoryResponse{
		ID:              createdHistory.ID,
		ServiceCenterID: createdHistory.ServiceCenterID,
		ServiceID:       createdHistory.ServiceID,
		Date:            createdHistory.Date.Time,
		Quantity:        createdHistory.Quantity,
		MinutesSpent:    minutesSpent,
		CreatedAt:       createdHistory.CreatedAt.Time,
		UpdatedAt:       createdHistory.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateServicePurchaseHistory(ctx context.Context, req *dto.UpdateServicePurchaseHistoryRequest) (*dto.ServicePurchaseHistoryResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateServicePurchaseHistoryParams{
		ServiceCenterID: req.ServiceCenterID,
		ServiceID:       req.ServiceID,
		Date:            dateFromTimePtr(req.Date),
		Quantity:        req.Quantity,
		MinutesSpent:    req.MinutesSpent,
		ID:              req.ID,
	}

	updatedHistory, err := s.store.UpdateServicePurchaseHistory(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateServicePurchaseHistory(service) -> UpdateServicePurchaseHistory(repo) params %v: %w", updateArgs, err))
	}

	updatedMinutesSpent := int32(0)
	if updatedHistory.MinutesSpent != nil {
		updatedMinutesSpent = *updatedHistory.MinutesSpent
	}

	return &dto.ServicePurchaseHistoryResponse{
		ID:              updatedHistory.ID,
		ServiceCenterID: updatedHistory.ServiceCenterID,
		ServiceID:       updatedHistory.ServiceID,
		Date:            updatedHistory.Date.Time,
		Quantity:        updatedHistory.Quantity,
		MinutesSpent:    updatedMinutesSpent,
		CreatedAt:       updatedHistory.CreatedAt.Time,
		UpdatedAt:       updatedHistory.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteServicePurchaseHistory(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteServicePurchaseHistory(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteServicePurchaseHistory(service) -> DeleteServicePurchaseHistory(repo) params %v: %w", id, err))
	}

	return nil
}

func (s *Service) ExtractDataFromServicePurchaseHistoryTemplateExcelFile(ctx context.Context, filePath string) ([]dto.ServicePurchaseHistoryExcelExtractionData, error) {
	const serviceColumnName = "A"
	const dateColumn = "B"
	const minutesSpent = "C"
	const quantityColumn = "D"
	const serviceIdColumn = "E"

	extractColumnOptions := excel_parser.ExtractColumnOptions{
		Columns:             []string{serviceColumnName, dateColumn, minutesSpent, quantityColumn, serviceIdColumn},
		IsAllowedEmptyValue: true,
		ExcelReadOptions: excel_parser.ExcelReadOptions{
			FilePath:      filePath,
			SheetName:     "История инвентаря машин",
			TrimSpaces:    true,
			SkipEmptyRows: true,
		},
	}
	extractedData, err := excel_parser.ExtractSpecificColumnsFromExcel(extractColumnOptions)
	if err != nil {
		return nil, apperr.Internal("Внутренняя ошибка", fmt.Errorf("GetDataFromExcel(service) -> ExtractSpecificColumnsFromExcel(excel_parser) params %v: %w", extractColumnOptions, err))
	}

	location, err := time.LoadLocation("Asia/Dushanbe")
	if err != nil {
		return nil, err
	}

	// min allowed date: 31/12/1999 (start of that day in Dushanbe)
	minDate := time.Date(1999, time.December, 31, 0, 0, 0, 0, location)

	// current time in Dushanbe
	now := time.Now().In(location)

	tempResult := make(map[int64]dto.ServicePurchaseHistoryExcelExtractionData)
	for rowNumber, rowValues := range extractedData {
		serviceIdStr, ok := rowValues[serviceIdColumn]
		if !ok || strings.TrimSpace(serviceIdStr) == "" {
			return nil, apperr.Validation("Отсутсвует serviceID", map[string]string{
				"Отсутсвует ID": fmt.Sprintf("В ячейке %s%d отсутсвует значение", serviceIdColumn, rowNumber),
			})
		}

		serviceId, err := strconv.ParseInt(serviceIdStr, 10, 64)
		if err != nil {
			return nil, apperr.Internal("Внутренняя ошибка", fmt.Errorf("GetDataFromExcel(service) -> ParseInt %s: %w", serviceIdStr, err))
		}

		serviceHistory, ok := tempResult[serviceId]
		if !ok {
			serviceName := strings.TrimSpace(rowValues[serviceColumnName])
			serviceHistory = dto.ServicePurchaseHistoryExcelExtractionData{
				Service: dto.ServiceInformation{
					Name: serviceName,
				},
				ExtractedData: []dto.ServicePurchaseHistoryExtractedData{},
			}
		}

		history := dto.ServicePurchaseHistoryExtractedData{}

		dateStr, ok := rowValues[dateColumn]
		if !ok || strings.TrimSpace(dateStr) == "" {
			history.Date = ""
			history.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		quantityStr, ok := rowValues[quantityColumn]
		if !ok || strings.TrimSpace(quantityStr) == "" {
			history.Quantity = 0
			history.QuantityError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        quantityStr,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		minutesSpentStr, ok := rowValues[minutesSpent]
		if !ok || strings.TrimSpace(minutesSpentStr) == "" {
			history.MinutesSpent = 0
		}

		if history.DateError != nil || history.QuantityError != nil || history.MinutesSpentError != nil {
			continue
		}

		date, err := excel_parser.ExcelDateToGoDate(dateStr)
		if err != nil {
			history.Date = ""
			history.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		quantity, err := strconv.ParseInt(quantityStr, 10, 64)
		if err != nil {
			history.Quantity = 0
			history.QuantityError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        quantityStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		if strings.TrimSpace(minutesSpentStr) != "" {
			minutes, err := strconv.ParseInt(minutesSpentStr, 10, 64)
			if err != nil {
				history.MinutesSpent = 0
				history.MinutesSpentError = &dto.ExcelError{
					Cell:         fmt.Sprintf("Ячейка %s%d", minutesSpent, rowNumber),
					Value:        minutesSpentStr,
					ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
				}
			} else {
				history.MinutesSpent = minutes
			}
		}

		if history.DateError != nil || history.QuantityError != nil || history.MinutesSpentError != nil {
			continue
		}

		if quantity <= 0 {
			history.Quantity = 0
			history.QuantityError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        fmt.Sprint(quantity),
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть больше 0",
			}
		}

		if date.Before(minDate) || date.After(now) {
			history.Date = ""
			history.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть позже 31/12/1999 но и не в 'будущем'",
			}
		}

		if history.MinutesSpent < 0 {
			history.MinutesSpent = 0
			history.MinutesSpentError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", minutesSpent, rowNumber),
				Value:        minutesSpentStr,
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть больше или равно 0",
			}
		}

		if history.DateError != nil || history.QuantityError != nil || history.MinutesSpentError != nil {
			continue
		}

		history.Date = date.Format(excel_parser.EXCEL_DATE_LAYOUT)
		history.Quantity = quantity

		serviceHistory.ExtractedData = append(serviceHistory.ExtractedData, history)
		tempResult[serviceId] = serviceHistory
	}

	var result []dto.ServicePurchaseHistoryExcelExtractionData
	for _, value := range tempResult {
		result = append(result, value)
	}

	return result, nil
}
