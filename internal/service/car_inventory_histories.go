package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"aka-backend/pkg/excel_parser"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Service) CreateCarInventoryHistory(ctx context.Context, req *dto.CreateCarInventoryHistoryRequest) (*dto.CarInventoryHistoryResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateCarInventoryHistoryParams{
		ServiceCenterID: req.ServiceCenterID,
		CarID:           req.CarID,
		Date:            dateFromTime(req.Date),
		Quantity:        req.Quantity,
		Action:          sqlc.SaleActionType(req.Action),
	}

	createdHistory, err := s.store.CreateCarInventoryHistory(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateCarInventoryHistory(service) -> CreateCarInventoryHistory(repo) params %v: %w", createArgs, err))
	}

	return &dto.CarInventoryHistoryResponse{
		ID:              createdHistory.ID,
		ServiceCenterID: createdHistory.ServiceCenterID,
		CarID:           createdHistory.CarID,
		Date:            createdHistory.Date.Time,
		Quantity:        createdHistory.Quantity,
		Action:          string(createdHistory.Action),
		CreatedAt:       createdHistory.CreatedAt.Time,
		UpdatedAt:       createdHistory.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateCarInventoryHistory(ctx context.Context, req *dto.UpdateCarInventoryHistoryRequest) (*dto.CarInventoryHistoryResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateCarInventoryHistoryParams{
		ServiceCenterID: req.ServiceCenterID,
		CarID:           req.CarID,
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

	updatedHistory, err := s.store.UpdateCarInventoryHistory(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateCarInventoryHistory(service) -> UpdateCarInventoryHistory(repo) params %v: %w", updateArgs, err))
	}

	return &dto.CarInventoryHistoryResponse{
		ID:              updatedHistory.ID,
		ServiceCenterID: updatedHistory.ServiceCenterID,
		CarID:           updatedHistory.CarID,
		Date:            updatedHistory.Date.Time,
		Quantity:        updatedHistory.Quantity,
		Action:          string(updatedHistory.Action),
		CreatedAt:       updatedHistory.CreatedAt.Time,
		UpdatedAt:       updatedHistory.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteCarInventoryHistory(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteCarInventoryHistory(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteCarInventoryHistory(service) -> DeleteCarInventoryHistory(repo) params %v: %w", id, err))
	}

	return nil
}

func (s *Service) ExtractDataFromCarInventoryHistoryTemplateExcelFile(ctx context.Context, filePath string) ([]dto.CarInventoryHistoryExcelExtractionData, error) {
	const dateColumn = "A"
	const carNameColumn = "B"
	const quantityColumn = "C"
	const operationColumn = "D"
	const carIdColumn = "E"

	extractColumnOptions := excel_parser.ExtractColumnOptions{
		Columns:             []string{dateColumn, carIdColumn, quantityColumn, operationColumn},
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

	tempResult := make(map[int64]dto.CarInventoryHistoryExcelExtractionData)
	for rowNumber, rowValues := range extractedData {
		carIdStr, ok := rowValues[carIdColumn]
		if !ok {
			return nil, apperr.Validation("Отсутсвует carID", map[string]string{
				"Отсутсвует ID": fmt.Sprintf("В ячейке %s%d отсутсвует значение", carIdColumn, rowNumber),
			})
		}

		if strings.TrimSpace(carIdStr) == "" {
			return nil, apperr.Validation("Отсутсвует carID", map[string]string{
				"Отсутсвует ID": fmt.Sprintf("В ячейке %s%d отсутсвует значение", carIdColumn, rowNumber),
			})
		}

		carId, err := strconv.ParseInt(carIdStr, 10, 64)
		if err != nil {
			return nil, apperr.Internal("Внутренняя ошибка", fmt.Errorf("GetDataFromExcel(service) -> ParseInt %s: %w", carIdStr, err))
		}

		carHistory, ok := tempResult[carId]
		if !ok {
			carInformation, err := s.store.Queries.GetCarByID(ctx, carId)
			if err != nil {
				pgErr := s.asPgError(err)
				if errors.Is(pgErr, pgx.ErrNoRows) {
					return nil, apperr.Validation("Неправильный carID", map[string]string{
						"Неправильный ID": fmt.Sprintf("В ячейке %s%d было указано неправильно ID, выбери машину в ячейке %s%d еще раз, и отправьте заново", carIdColumn, rowNumber, carNameColumn, rowNumber),
					})
				}

				return nil, apperr.Internal("Внутренняя ошибка", fmt.Errorf("GetDataFromExcel(service) -> GetCarByID params %d: %w", carId, err))
			}

			carHistory = dto.CarInventoryHistoryExcelExtractionData{
				Car: dto.CarInformation{
					ID:               carInformation.ID,
					Name:             carInformation.Name,
					Model:            carInformation.Model,
					TransmissionType: carInformation.TransmissionType,
					Configuration:    carInformation.Configuration,
					DriveType:        carInformation.DriveType,
				},
				ExtractedData: []dto.CarInventoryHistoryExtractedData{},
			}
		}

		historicalData := dto.CarInventoryHistoryExtractedData{}
		quantityIdStr, ok := rowValues[quantityColumn]
		if !ok {
			historicalData.Quantity = 0
			historicalData.QuantityExcelError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        "",
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		dateStr, ok := rowValues[dateColumn]
		if !ok {
			historicalData.Date = ""
			historicalData.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        "",
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		operationStr, ok := rowValues[operationColumn]
		if !ok {
			historicalData.Operation = ""
			historicalData.OperationError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейки %s%d", operationColumn, rowNumber),
				Value:        "",
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		if historicalData.DateError != nil || historicalData.QuantityExcelError != nil || historicalData.OperationError != nil {
			continue
		}

		quantity, err := strconv.ParseInt(quantityIdStr, 10, 64)
		if err != nil {
			historicalData.Quantity = 0
			historicalData.QuantityExcelError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        quantityIdStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		date, err := excel_parser.ExcelDateToGoDate(dateStr)
		if err != nil {
			historicalData.Date = ""
			historicalData.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		operation, err := strconv.ParseInt(operationStr, 10, 64)
		if err != nil {
			historicalData.Operation = ""
			historicalData.OperationError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейки %s%d", operationColumn, rowNumber),
				Value:        operationStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		}

		if historicalData.DateError != nil || historicalData.QuantityExcelError != nil || historicalData.OperationError != nil {
			continue
		}

		if quantity <= 0 {
			historicalData.Quantity = 0
			historicalData.QuantityExcelError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        fmt.Sprint(quantity),
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть больше 0",
			}
		}

		if date.Before(minDate) || date.After(now) {
			historicalData.Date = ""
			historicalData.DateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", dateColumn, rowNumber),
				Value:        dateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть позже 31/12/1999 но и не в 'будущем'",
			}
		}

		if operation != 0 && operation != 1 {
			historicalData.Operation = ""
			historicalData.OperationError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейки %s%d", operationColumn, rowNumber),
				Value:        operationStr,
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть либо 0 - Закупка, 1 - Продажа",
			}
		}

		if historicalData.DateError != nil || historicalData.QuantityExcelError != nil || historicalData.OperationError != nil {
			continue
		}

		historicalData.Date = date.Format(excel_parser.EXCEL_DATE_LAYOUT)
		historicalData.Quantity = quantity
		switch operation {
		case 0:
			historicalData.Operation = string(sqlc.SaleActionTypeValue0)
		case 1:
			historicalData.Operation = string(sqlc.SaleActionTypeValue1)
		}

		carHistory.ExtractedData = append(carHistory.ExtractedData, historicalData)
		tempResult[carId] = carHistory
	}

	var result []dto.CarInventoryHistoryExcelExtractionData
	for _, value := range tempResult {
		result = append(result, value)
	}

	return result, nil
}
