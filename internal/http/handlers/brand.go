package handlers

import (
	"aka-backend/internal/dto"
	"net/http"
)

func (h *Handlers) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateBrandRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	created, err := h.service.CreateBrand(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *Handlers) UpdateBrand(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateBrandRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, r, err)
		return
	}

	updated, err := h.service.UpdateBrand(r.Context(), &req)
	if err != nil {
		WriteError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *Handlers) DeleteBrand(w http.ResponseWriter, r *http.Request) {
	id, err := h.readInt64URLParam(r, "id")
	if err != nil {
		WriteError(w, r, err)
		return
	}

	if err := h.service.DeleteBrand(r.Context(), id); err != nil {
		WriteError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
