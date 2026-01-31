package handlers

import (
	"net/http"
)

func (h *Handlers) ExtractCarInventoryHistoryFromExcel(w http.ResponseWriter, r *http.Request) {
	path, err := h.saveImportExcelFile(r, "car_inventory_history")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	data, err := h.service.ExtractDataFromCarInventoryHistoryTemplateExcelFile(r.Context(), path)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *Handlers) ExtractCarStockFromExcel(w http.ResponseWriter, r *http.Request) {
	path, err := h.saveImportExcelFile(r, "car_stock")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	data, err := h.service.ExtractDataFromCarStockTemplateExcelFile(r.Context(), path)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *Handlers) ExtractServicePurchaseHistoryFromExcel(w http.ResponseWriter, r *http.Request) {
	path, err := h.saveImportExcelFile(r, "service_purchase_history")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	data, err := h.service.ExtractDataFromServicePurchaseHistoryTemplateExcelFile(r.Context(), path)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *Handlers) ExtractSparePartInventoryHistoryFromExcel(w http.ResponseWriter, r *http.Request) {
	path, err := h.saveImportExcelFile(r, "spare_part_inventory_history")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	data, err := h.service.ExtractDataFromSparePartInventoryHistoryTemplateExcelFile(r.Context(), path)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *Handlers) ExtractStaffFromExcel(w http.ResponseWriter, r *http.Request) {
	path, err := h.saveImportExcelFile(r, "staff")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	data, err := h.service.ExtractDataFromStaffTemplateExcelFile(r.Context(), path)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}
