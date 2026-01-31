package handlers

import (
	"aka-backend/internal/dto"
	"net/http"
)

func (h *Handlers) CreateServiceCenter(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateServiceCenterRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	created, err := h.service.CreateServiceCenter(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *Handlers) UpdateServiceCenter(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateServiceCenterRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	updated, err := h.service.UpdateServiceCenter(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *Handlers) DeleteServiceCenter(w http.ResponseWriter, r *http.Request) {
	id, err := h.readInt64URLParam(r, "id")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	if err := h.service.DeleteServiceCenter(r.Context(), id); err != nil {
		WriteError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
