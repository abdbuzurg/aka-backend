package handlers

import (
	"aka-backend/internal/dto"
	"net/http"
)

func (h *Handlers) CreateCarInventoryHistory(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateCarInventoryHistoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	created, err := h.service.CreateCarInventoryHistory(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *Handlers) UpdateCarInventoryHistory(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateCarInventoryHistoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	updated, err := h.service.UpdateCarInventoryHistory(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *Handlers) DeleteCarInventoryHistory(w http.ResponseWriter, r *http.Request) {
	id, err := h.readInt64URLParam(r, "id")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	if err := h.service.DeleteCarInventoryHistory(r.Context(), id); err != nil {
		WriteError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
