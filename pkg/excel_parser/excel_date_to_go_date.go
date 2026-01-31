package excel_parser

import "time"

// 02 - day
// 01 - month
// 2006 - year
// so the format is dd/mm/yyyy
const EXCEL_DATE_LAYOUT = "02/01/2006"

func ExcelDateToGoDate(date string) (*time.Time, error) {
	location, _ := time.LoadLocation("Asia/Dushanbe")

	t, err := time.ParseInLocation(EXCEL_DATE_LAYOUT, date, location)
	if err != nil {
		return nil, err
	}

	return &t, nil
}
