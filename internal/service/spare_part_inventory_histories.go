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

func (s *Service) CreateSparePartInventoryHistory(ctx context.Context, req *dto.CreateSparePartInventoryHistoryRequest) (*dto.SparePartInventoryHistoryResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateSparePartInventoryHistoryParams{
		ServiceCenterID: req.ServiceCenterID,
		SparePartID:     req.SparePartID,
		Date:            dateFromTime(req.Date),
		Quantity:        req.Quantity,
		Action:          sqlc.SaleActionType(req.Action),
	}

	createdHistory, err := s.store.CreateSparePartInventoryHistory(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateSparePartInventoryHistory(service) -> CreateSparePartInventoryHistory(repo) params %v: %w", createArgs, err))
	}

	return &dto.SparePartInventoryHistoryResponse{
		ID:              createdHistory.ID,
		ServiceCenterID: createdHistory.ServiceCenterID,
		SparePartID:     createdHistory.SparePartID,
		Date:            createdHistory.Date.Time,
		Quantity:        createdHistory.Quantity,
		Action:          string(createdHistory.Action),
		CreatedAt:       createdHistory.CreatedAt.Time,
		UpdatedAt:       createdHistory.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateSparePartInventoryHistory(ctx context.Context, req *dto.UpdateSparePartInventoryHistoryRequest) (*dto.SparePartInventoryHistoryResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateSparePartInventoryHistoryParams{
		ServiceCenterID: req.ServiceCenterID,
		SparePartID:     req.SparePartID,
		Date:            dateFromTimePtr(req.Date),
		Quantity:        req.Quantity,
		Action:          sqlc.NullSaleActionType{},
		ID:              req.ID,
	}
	if req.Action != nil {
		updateArgs.Action = sqlc.NullSaleActionType{
			SaleActionType: sqlc.SaleActionType(*req.Action),
			Valid:          true,
		}
	}

	updatedHistory, err := s.store.UpdateSparePartInventoryHistory(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateSparePartInventoryHistory(service) -> UpdateSparePartInventoryHistory(repo) params %v: %w", updateArgs, err))
	}

	return &dto.SparePartInventoryHistoryResponse{
		ID:              updatedHistory.ID,
		ServiceCenterID: updatedHistory.ServiceCenterID,
		SparePartID:     updatedHistory.SparePartID,
		Date:            updatedHistory.Date.Time,
		Quantity:        updatedHistory.Quantity,
		Action:          string(updatedHistory.Action),
		CreatedAt:       updatedHistory.CreatedAt.Time,
		UpdatedAt:       updatedHistory.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteSparePartInventoryHistory(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteSparePartInventoryHistory(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteSparePartInventoryHistory(service) -> DeleteSparePartInventoryHistory(repo) params %v: %w", id, err))
	}

	return nil
}

func (s *Service) ExtractDataFromSparePartInventoryHistoryTemplateExcelFile(ctx context.Context, filePath string) ([]dto.SparePartInventoryHistoryExcelExtractionData, error) {
	const sparePartNameColumn = "A"
	const quantityColumn = "B"
	const operationColumn = "C"
	const dateColumn = "D"
	const sparePartIdColumn = "E"

	extractColumnOptions := excel_parser.ExtractColumnOptions{
		Columns:             []string{sparePartNameColumn, quantityColumn, operationColumn, dateColumn, sparePartIdColumn},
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

	tempResult := make(map[int64]dto.SparePartInventoryHistoryExcelExtractionData)
	for rowNumber, rowValues := range extractedData {
		sparePartIdStr, ok := rowValues[sparePartIdColumn]
		if !ok || strings.TrimSpace(sparePartIdStr) == "" {
			return nil, apperr.Validation("Отсутсвует sparePartID", map[string]string{
				"Отсутсвует ID": fmt.Sprintf("В ячейке %s%d отсутсвует значение", sparePartIdColumn, rowNumber),
			})
		}

		sparePartId, err := strconv.ParseInt(sparePartIdStr, 10, 64)
		if err != nil {
			return nil, apperr.Internal("Внутренняя ошибка", fmt.Errorf("GetDataFromExcel(service) -> ParseInt %s: %w", sparePartIdStr, err))
		}

		sparePartHistory, ok := tempResult[sparePartId]
		if !ok {
			sparePartName := strings.TrimSpace(rowValues[sparePartNameColumn])
			sparePartHistory = dto.SparePartInventoryHistoryExcelExtractionData{
				SparePart: dto.SparePartInformation{
					Name: sparePartName,
				},
				ExtractedData: []dto.SparePartInventoryHistoryExtractedData{},
			}
		}

		history := dto.SparePartInventoryHistoryExtractedData{}

		quantityStr, ok := rowValues[quantityColumn]
		if !ok || strings.TrimSpace(quantityStr) == "" {
			history.Quantity = 0
			history.QuantityError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        quantityStr,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		dateStr, ok := rowValues[dateColumn]
		if !ok || strings.TrimSpace(dateStr) == "" {
			history.Date = ""
			history.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		operationStr, ok := rowValues[operationColumn]
		if !ok || strings.TrimSpace(operationStr) == "" {
			history.Operation = ""
			history.OperationError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейки %s%d", operationColumn, rowNumber),
				Value:        operationStr,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		if history.DateError != nil || history.QuantityError != nil || history.OperationError != nil {
			continue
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

		date, err := excel_parser.ExcelDateToGoDate(dateStr)
		if err != nil {
			history.Date = ""
			history.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		operation, err := strconv.ParseInt(operationStr, 10, 64)
		if err != nil {
			history.Operation = ""
			history.OperationError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейки %s%d", operationColumn, rowNumber),
				Value:        operationStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		if history.DateError != nil || history.QuantityError != nil || history.OperationError != nil {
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

		if operation != 0 && operation != 1 {
			history.Operation = ""
			history.OperationError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейки %s%d", operationColumn, rowNumber),
				Value:        operationStr,
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть либо 0 - Закупка, 1 - Продажа",
			}
		}

		if history.DateError != nil || history.QuantityError != nil || history.OperationError != nil {
			continue
		}

		history.Date = date.Format(excel_parser.EXCEL_DATE_LAYOUT)
		history.Quantity = quantity
		switch operation {
		case 0:
			history.Operation = string(sqlc.SaleActionTypeValue0)
		case 1:
			history.Operation = string(sqlc.SaleActionTypeValue1)
		}

		sparePartHistory.ExtractedData = append(sparePartHistory.ExtractedData, history)
		tempResult[sparePartId] = sparePartHistory
	}

	var result []dto.SparePartInventoryHistoryExcelExtractionData
	for _, value := range tempResult {
		result = append(result, value)
	}

	return result, nil
}
