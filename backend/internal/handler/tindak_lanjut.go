package handler

import (
	"net/http"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/service"
)

// ---- tindak lanjut (M4-04) ----

func (h *Handler) tambahTindakLanjut(w http.ResponseWriter, r *http.Request) {
	id, err := idBA(r)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	var in service.InputTindakLanjutBaru
	if err := bacaJSON(w, r, &in); err != nil {
		h.galat(w, r, err)
		return
	}
	tl, err := h.svc.TambahTindakLanjut(r.Context(), principal(r), id, in)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusCreated, tl)
}

func (h *Handler) perbaruiTindakLanjut(w http.ResponseWriter, r *http.Request) {
	id, err := idBA(r)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	var in service.InputPerbaruiTindakLanjut
	if err := bacaJSON(w, r, &in); err != nil {
		h.galat(w, r, err)
		return
	}
	tl, err := h.svc.PerbaruiTindakLanjut(r.Context(), principal(r), id, in)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, tl)
}
