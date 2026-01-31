package handlers

import (
	"aka-backend/internal/dto"
	"net/http"
)

func (h *Handlers) CreateSparePartInventoryHistory(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSparePartInventoryHistoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	created, err := h.service.CreateSparePartInventoryHistory(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *Handlers) UpdateSparePartInventoryHistory(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateSparePartInventoryHistoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	updated, err := h.service.UpdateSparePartInventoryHistory(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *Handlers) DeleteSparePartInventoryHistory(w http.ResponseWriter, r *http.Request) {
	id, err := h.readInt64URLParam(r, "id")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	if err := h.service.DeleteSparePartInventoryHistory(r.Context(), id); err != nil {
		WriteError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
