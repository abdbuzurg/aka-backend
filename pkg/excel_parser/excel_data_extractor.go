package excel_parser

import (
	"fmt"
	"strings"

	"aka-backend/internal/apperr"
	"github.com/xuri/excelize/v2"
)

type ExcelReadOptions struct {
	// Path to Excel file that should be extracted
	FilePath string

	// Sheet Name of Excel file from data is extracted
	SheetName string

	// Should the data be trimmed
	TrimSpaces bool

	// Should empty rows are considered
	SkipEmptyRows bool
}

// Gets excel file an extracts all the possible information from it starting from row 2
// Row 1 is considered a header row and is not extracted.
func ExtractDataFromExcel(options ExcelReadOptions) (map[int]map[string]string, error) {
	if strings.TrimSpace(options.FilePath) == "" {
		return nil, apperr.Validation("file path is required", map[string]string{
			"filePath": "required",
		})
	}

	file, err := excelize.OpenFile(options.FilePath)
	if err != nil {
		return nil, apperr.Internal("internal error", fmt.Errorf("open excel file: %w", err))
	}
	defer func() { _ = file.Close() }()

	sheetName := options.SheetName
	if strings.TrimSpace(sheetName) == "" {
		sheets := file.GetSheetList()
		if len(sheets) == 0 {
			return nil, apperr.NotFound("no sheets found in excel file")
		}
		sheetName = sheets[0]
	}

	rows, err := file.GetRows(sheetName)
	if err != nil {
		return nil, apperr.Internal("internal error", fmt.Errorf("read rows from sheet %q: %w", sheetName, err))
	}
	if len(rows) == 0 {
		return map[int]map[string]string{}, nil
	}

	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	if maxCols == 0 {
		return map[int]map[string]string{}, nil
	}

	columns := make([]string, maxCols)
	for i := 0; i < maxCols; i++ {
		columnName, colErr := excelize.ColumnNumberToName(i + 1)
		if colErr != nil {
			return nil, apperr.Internal("internal error", fmt.Errorf("could not convert column number to name: %w", colErr))
		}
		columns[i] = columnName
	}

	result := make(map[int]map[string]string, len(rows))
	for rowIndex, row := range rows[1:] {
		excelRow := rowIndex + 2
		if options.SkipEmptyRows {
			isEmpty := true
			for i := 0; i < len(columns); i++ {
				cell := ""
				if i < len(row) {
					cell = row[i]
				}
				if options.TrimSpaces {
					cell = strings.TrimSpace(cell)
				}
				if cell != "" {
					isEmpty = false
					break
				}
			}
			if isEmpty {
				continue
			}
		}

		rowMap := make(map[string]string, len(columns))
		for i, column := range columns {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			if options.TrimSpaces {
				cell = strings.TrimSpace(cell)
			}
			rowMap[column] = cell
		}
		result[excelRow] = rowMap
	}

	return result, nil
}
