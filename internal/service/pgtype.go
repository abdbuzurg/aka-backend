package service

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func dateFromTime(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

func dateFromTimePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{Valid: false}
	}

	return pgtype.Date{Time: *t, Valid: true}
}

func timePtrFromDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}

	t := d.Time
	return &t
}

func stringFromAny(v interface{}) string {
	if v == nil {
		return ""
	}

	if s, ok := v.(string); ok {
		return s
	}

	return fmt.Sprint(v)
}

func stringFromPtr(v *string) string {
	if v == nil {
		return ""
	}

	return *v
}

func int64FromPtr(v *int64) int64 {
	if v == nil {
		return 0
	}

	return *v
}
