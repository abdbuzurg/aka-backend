package excel_parser

import (
	"fmt"
	"strings"

	"aka-backend/internal/apperr"
)

type ExtractColumnOptions struct {
	// Columns are Excel columns not headers (A, B, C, ...)
	Columns []string

	// Should empty values be allowed
	IsAllowedEmptyValue bool

	ExcelReadOptions
}

// Gets data from excel file and extracts only specific columns
func ExtractSpecificColumnsFromExcel(options ExtractColumnOptions) (map[int]map[string]string, error) {
	extractedData, err := ExtractDataFromExcel(options.ExcelReadOptions)
	if err != nil {
		return map[int]map[string]string{}, err
	}

	if len(options.Columns) == 0 {
		return map[int]map[string]string{}, apperr.Validation("no columns provided", map[string]string{
			"columns": "required",
		})
	}

	normalizedColumns := make([]string, 0, len(options.Columns))
	seen := make(map[string]struct{}, len(options.Columns))
	for _, column := range options.Columns {
		normalized := strings.ToUpper(strings.TrimSpace(column))
		if normalized == "" {
			return map[int]map[string]string{}, apperr.Validation("column name is empty", map[string]string{
				"columns": "empty",
			})
		}
		if _, exists := seen[normalized]; exists {
			return map[int]map[string]string{}, apperr.Validation("duplicate column", map[string]string{
				"columns": normalized,
			})
		}
		seen[normalized] = struct{}{}
		normalizedColumns = append(normalizedColumns, normalized)
	}

	result := make(map[int]map[string]string, len(extractedData))
	for row, rowData := range extractedData {
		rowResult := make(map[string]string, len(normalizedColumns))
		for _, column := range normalizedColumns {
			value, exists := rowData[column]
			if !exists {
				return map[int]map[string]string{}, apperr.NotFound(fmt.Sprintf("column %q not found", column))
			}
			if !options.IsAllowedEmptyValue && strings.TrimSpace(value) == "" {
				return map[int]map[string]string{}, apperr.Validation("empty value", map[string]string{
					"column": column,
					"row":    fmt.Sprintf("%d", row),
				})
			}
			rowResult[column] = value
		}
		result[row] = rowResult
	}

	return result, nil
}
