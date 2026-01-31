package handlers

import (
	"aka-backend/internal/dto"
	"net/http"
)

func (h *Handlers) UpsertCarStock(w http.ResponseWriter, r *http.Request) {
	var req dto.UpsertCarStockRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	carStock, err := h.service.UpsertCarStock(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, carStock)
}
