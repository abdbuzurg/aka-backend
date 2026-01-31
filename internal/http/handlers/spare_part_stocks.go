package handlers

import (
	"aka-backend/internal/dto"
	"net/http"
)

func (h *Handlers) UpsertSparePartStock(w http.ResponseWriter, r *http.Request) {
	var req dto.UpsertSparePartStockRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	sparePartStock, err := h.service.UpsertSparePartStock(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, sparePartStock)
}
