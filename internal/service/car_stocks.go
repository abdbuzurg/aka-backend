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

	"github.com/jackc/pgx/v5"
)

func (s *Service) UpsertCarStock(ctx context.Context, req *dto.UpsertCarStockRequest) (*dto.CarStockResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	upsertArgs := sqlc.UpsertCarStockParams{
		ServiceCenterID: req.ServiceCenterID,
		CarID:           req.CarID,
		Quantity:        req.Quantity,
	}

	carStock, err := s.store.UpsertCarStock(ctx, upsertArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpsertCarStock(service) -> UpsertCarStock(repo) params %v: %w", upsertArgs, err))
	}

	return &dto.CarStockResponse{
		ID:              carStock.ID,
		ServiceCenterID: carStock.ServiceCenterID,
		CarID:           carStock.CarID,
		Quantity:        carStock.Quantity,
		CreatedAt:       carStock.CreatedAt.Time,
		UpdatedAt:       carStock.UpdatedAt.Time,
	}, nil
}

func (s *Service) ExtractDataFromCarStockTemplateExcelFile(ctx context.Context, filePath string) ([]dto.CarStockExcelExtractionData, error) {
	const carNameColumn = "A"
	const quantityColumn = "B"
	const carIdColumn = "C"

	extractColumnOptions := excel_parser.ExtractColumnOptions{
		Columns:             []string{carIdColumn, quantityColumn},
		IsAllowedEmptyValue: true,
		ExcelReadOptions: excel_parser.ExcelReadOptions{
			FilePath:      filePath,
			SheetName:     "Продажи Машин",
			TrimSpaces:    true,
			SkipEmptyRows: true,
		},
	}
	extractedData, err := excel_parser.ExtractSpecificColumnsFromExcel(extractColumnOptions)
	if err != nil {
		return nil, apperr.Internal("Внутренняя ошибка", fmt.Errorf("GetDataFromExcel(service) -> ExtractSpecificColumnsFromExcel(excel_parser) params %v: %w", extractColumnOptions, err))
	}

	tempResult := make(map[int64]dto.CarStockExcelExtractionData)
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

			carHistory = dto.CarStockExcelExtractionData{
				Car: dto.CarInformation{
					ID:               carInformation.ID,
					Name:             carInformation.Name,
					Model:            carInformation.Model,
					TransmissionType: carInformation.TransmissionType,
					Configuration:    carInformation.Configuration,
					DriveType:        carInformation.DriveType,
				},
				ExtractedData: []dto.CarStockExtractedData{},
			}
		}

		historicalData := dto.CarStockExtractedData{}
		quantityIdStr, ok := rowValues[quantityColumn]
		if !ok || strings.TrimSpace(quantityIdStr) == "" {
			historicalData.Quantity = 0
			historicalData.QuantityExcelError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        quantityIdStr,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		}

		if historicalData.QuantityExcelError != nil {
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

		if historicalData.QuantityExcelError != nil {
			continue
		}

		if quantity < 0 {
			historicalData.Quantity = 0
			historicalData.QuantityExcelError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", quantityColumn, rowNumber),
				Value:        fmt.Sprint(quantity),
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть больше или равно 0",
			}
		}

		if historicalData.QuantityExcelError != nil {
			continue
		}

		historicalData.Quantity = quantity

		carHistory.ExtractedData = append(carHistory.ExtractedData, historicalData)
		tempResult[carId] = carHistory
	}

	var result []dto.CarStockExcelExtractionData
	for _, value := range tempResult {
		result = append(result, value)
	}

	return result, nil
}
