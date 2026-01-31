package handlers

import (
	"aka-backend/internal/apperr"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const importExcelDir = "storage/import_excel"

func (h *Handlers) saveImportExcelFile(r *http.Request, prefix string) (string, error) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return "", apperr.Validation("invalid multipart form", map[string]string{
			"file": "invalid multipart form",
		})
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		return "", apperr.Validation("file is required", map[string]string{
			"file": "required",
		})
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		ext = ".xlsx"
	}

	if err := os.MkdirAll(importExcelDir, 0o755); err != nil {
		return "", apperr.Internal("internal error", err)
	}

	filename := fmt.Sprintf("%s_%s%s", prefix, time.Now().Format("20060102_150405"), ext)
	path := filepath.Join(importExcelDir, filename)

	out, err := os.Create(path)
	if err != nil {
		return "", apperr.Internal("internal error", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		return "", apperr.Internal("internal error", err)
	}

	return path, nil
}
