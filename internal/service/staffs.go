package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"aka-backend/pkg/excel_parser"
	"context"
	"fmt"
	"strings"
	"time"
)

func (s *Service) CreateStaff(ctx context.Context, req *dto.CreateStaffRequest) (*dto.StaffResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateStaffParams{
		ServiceCenterID: req.ServiceCenterID,
		Name:            req.Name,
		Position:        req.Position,
		HireDate:        dateFromTimePtr(req.HireDate),
		FireDate:        dateFromTimePtr(req.FireDate),
	}

	createdStaff, err := s.store.CreateStaff(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateStaff(service) -> CreateStaff(repo) params %v: %w", createArgs, err))
	}

	return &dto.StaffResponse{
		ID:              createdStaff.ID,
		ServiceCenterID: createdStaff.ServiceCenterID,
		Name:            createdStaff.Name,
		Position:        createdStaff.Position,
		HireDate:        timePtrFromDate(createdStaff.HireDate),
		FireDate:        timePtrFromDate(createdStaff.FireDate),
		CreatedAt:       createdStaff.CreatedAt.Time,
		UpdatedAt:       createdStaff.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateStaff(ctx context.Context, req *dto.UpdateStaffRequest) (*dto.StaffResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateStaffParams{
		ServiceCenterID: req.ServiceCenterID,
		Name:            req.Name,
		Position:        req.Position,
		HireDate:        dateFromTimePtr(req.HireDate),
		FireDate:        dateFromTimePtr(req.FireDate),
		ID:              req.ID,
	}

	updatedStaff, err := s.store.UpdateStaff(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateStaff(service) -> UpdateStaff(repo) params %v: %w", updateArgs, err))
	}

	return &dto.StaffResponse{
		ID:              updatedStaff.ID,
		ServiceCenterID: updatedStaff.ServiceCenterID,
		Name:            updatedStaff.Name,
		Position:        updatedStaff.Position,
		HireDate:        timePtrFromDate(updatedStaff.HireDate),
		FireDate:        timePtrFromDate(updatedStaff.FireDate),
		CreatedAt:       updatedStaff.CreatedAt.Time,
		UpdatedAt:       updatedStaff.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteStaff(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteStaff(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteStaff(service) -> DeleteStaff(repo) params %v: %w", id, err))
	}

	return nil
}

func (s *Service) ExtractDataFromStaffTemplateExcelFile(ctx context.Context, filePath string) ([]dto.StaffExcelExtractionData, error) {
	const fullNameColumn = "A"
	const positionColumn = "B"
	const hireDateColumn = "C"
	const fireDateColumn = "D"

	extractColumnOptions := excel_parser.ExtractColumnOptions{
		Columns:             []string{fullNameColumn, positionColumn, hireDateColumn, fireDateColumn},
		IsAllowedEmptyValue: true,
		ExcelReadOptions: excel_parser.ExcelReadOptions{
			FilePath:      filePath,
			SheetName:     "Работники Сервис Центра",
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

	result := dto.StaffExcelExtractionData{
		ExtractedData: []dto.StaffExtractedData{},
	}

	for rowNumber, rowValues := range extractedData {
		history := dto.StaffExtractedData{}
		var hireDateParsed *time.Time
		var fireDateParsed *time.Time

		fullName, ok := rowValues[fullNameColumn]
		if !ok || strings.TrimSpace(fullName) == "" {
			history.FullName = ""
			history.FullNameError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", fullNameColumn, rowNumber),
				Value:        fullName,
				ErrorMessage: excel_parser.EXCEL_CELL_EMPTY_ERROR,
			}
		} else {
			history.FullName = fullName
		}

		position, ok := rowValues[positionColumn]
		if ok {
			history.Position = position
		}

		hireDateStr, ok := rowValues[hireDateColumn]
		if ok && strings.TrimSpace(hireDateStr) != "" {
			hireDate, err := excel_parser.ExcelDateToGoDate(hireDateStr)
			if err != nil {
			history.HireDate = ""
			history.HireDateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", hireDateColumn, rowNumber),
				Value:        hireDateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
			}
		} else if hireDate.Before(minDate) || hireDate.After(now) {
			history.HireDate = ""
			history.HireDateError = &dto.ExcelError{
				Cell:         fmt.Sprintf("Ячейка %s%d", hireDateColumn, rowNumber),
				Value:        hireDateStr,
				ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть позже 31/12/1999 но и не в 'будущем'",
			}
		} else {
			hireDateParsed = hireDate
			history.HireDate = hireDate.Format(excel_parser.EXCEL_DATE_LAYOUT)
		}
	}

		fireDateStr, ok := rowValues[fireDateColumn]
		if ok && strings.TrimSpace(fireDateStr) != "" {
			fireDate, err := excel_parser.ExcelDateToGoDate(fireDateStr)
			if err != nil {
				history.FireDate = ""
				history.FireDateError = &dto.ExcelError{
					Cell:         fmt.Sprintf("Ячейка %s%d", fireDateColumn, rowNumber),
					Value:        fireDateStr,
					ErrorMessage: excel_parser.EXCEL_CELL_INVALID_VALUE_TYPE_ERROR,
				}
			} else if fireDate.Before(minDate) || fireDate.After(now) {
				history.FireDate = ""
				history.FireDateError = &dto.ExcelError{
					Cell:         fmt.Sprintf("Ячейка %s%d", fireDateColumn, rowNumber),
					Value:        fireDateStr,
					ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": должно быть позже 31/12/1999 но и не в 'будущем'",
				}
			} else {
				fireDateParsed = fireDate
				history.FireDate = fireDate.Format(excel_parser.EXCEL_DATE_LAYOUT)
			}
		}

		if history.HireDateError == nil && history.FireDateError == nil && hireDateParsed != nil && fireDateParsed != nil {
			if fireDateParsed.Before(*hireDateParsed) {
				history.FireDate = ""
				history.FireDateError = &dto.ExcelError{
					Cell:         fmt.Sprintf("Ячейка %s%d", fireDateColumn, rowNumber),
					Value:        fireDateStr,
					ErrorMessage: excel_parser.EXCEL_CELL_VALIDATION_ERROR + ": дата увольнения должна быть позже даты приема",
				}
			}
		}

		if history.FullNameError != nil || history.PositionError != nil || history.HireDateError != nil || history.FireDateError != nil {
			continue
		}

		result.ExtractedData = append(result.ExtractedData, history)
	}

	return []dto.StaffExcelExtractionData{result}, nil
}
