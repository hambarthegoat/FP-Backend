// Package handler berisi HTTP handler: parsing JSON, validasi format dasar,
// dan penulisan respons. Aturan bisnis ada di package service.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/middleware"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/service"
	"github.com/hambarthegoat/FP-Backend/internal/token"
)

type Handler struct {
	svc *service.Service
	log *slog.Logger
}

// Baru menyusun router lengkap beserta middleware.
func Baru(svc *service.Service, tok *token.Issuer, log *slog.Logger) http.Handler {
	h := &Handler{svc: svc, log: log}
	mux := http.NewServeMux()
	auth := middleware.Autentikasi(tok)
	lindungi := func(fn http.HandlerFunc, peran ...model.Peran) http.Handler {
		return auth(middleware.WajibPeran(peran...)(fn))
	}
	const (
		mhs  = model.PeranMahasiswa
		koor = model.PeranKoordinator
	)

	mux.HandleFunc("GET /healthz", h.kesehatan)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)

	mux.Handle("POST /api/v1/kelompok/impor", lindungi(h.imporKelompok, koor))
	mux.Handle("GET /api/v1/kelompok", lindungi(h.daftarKelompok))
	mux.Handle("GET /api/v1/kelompok/{kode}/sprint-review", lindungi(h.daftarSprintReview))
	mux.Handle("POST /api/v1/kelompok/{kode}/sprint-review", lindungi(h.catatSprintReview, mhs, koor))

	mux.Handle("GET /api/v1/berita-acara/{id}", lindungi(h.detailBeritaAcara))
	mux.Handle("PUT /api/v1/berita-acara/{id}", lindungi(h.simpanDraf, mhs))
	mux.Handle("POST /api/v1/berita-acara/{id}/ajukan", lindungi(h.ajukan, mhs))

	mux.Handle("POST /api/v1/berita-acara/{id}/tindak-lanjut", lindungi(h.tambahTindakLanjut, mhs))
	mux.Handle("PATCH /api/v1/tindak-lanjut/{id}", lindungi(h.perbaruiTindakLanjut, mhs))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apperr.Tulis(w, apperr.Baru(http.StatusNotFound, "TIDAK_DITEMUKAN", "Endpoint tidak ditemukan", nil))
	})

	return middleware.RequestID(middleware.Log(log)(middleware.Pulihkan(log)(mux)))
}

func (h *Handler) galat(w http.ResponseWriter, r *http.Request, err error) {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		apperr.Tulis(w, ae)
		return
	}
	h.log.ErrorContext(r.Context(), "galat_internal",
		slog.String("request_id", middleware.AmbilRequestID(r.Context())),
		slog.String("error", err.Error()))
	apperr.Tulis(w, apperr.Baru(http.StatusInternalServerError, "INTERNAL", "Terjadi kesalahan pada server", nil))
}

func bacaJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return apperr.ValidasiField("body", "JSON tidak valid: "+err.Error())
	}
	return nil
}

func principal(r *http.Request) model.Principal {
	p, _ := middleware.AmbilPrincipal(r.Context())
	return p
}

var polaUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// idBA mengambil {id} dari path; id yang bukan UUID langsung dianggap tidak ditemukan.
func idBA(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !polaUUID.MatchString(id) {
		return "", apperr.TidakDitemukan()
	}
	return id, nil
}

func paginasi(r *http.Request) (halaman, perHalaman int, err error) {
	var f apperr.Fields
	halaman, perHalaman = 1, 20
	q := r.URL.Query()
	if v := q.Get("halaman"); v != "" {
		if n, e := strconv.Atoi(v); e != nil || n < 1 {
			f.Tambah("halaman", "harus bilangan bulat >= 1")
		} else {
			halaman = n
		}
	}
	if v := q.Get("per_halaman"); v != "" {
		if n, e := strconv.Atoi(v); e != nil || n < 1 || n > 100 {
			f.Tambah("per_halaman", "harus antara 1 dan 100")
		} else {
			perHalaman = n
		}
	}
	if f.Ada() {
		return 0, 0, apperr.Validasi("", f)
	}
	return halaman, perHalaman, nil
}

// ---- endpoint ----

func (h *Handler) kesehatan(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Kesehatan(r.Context()); err != nil {
		h.log.WarnContext(r.Context(), "healthz_database_gagal",
			slog.String("request_id", middleware.AmbilRequestID(r.Context())),
			slog.String("error", err.Error()))
		apperr.TulisJSON(w, http.StatusServiceUnavailable, model.Kesehatan{Status: "gagal", Database: "gagal", Pekerja: "ok"})
		return
	}
	// Status pekerja latar baru diperiksa lewat heartbeat setelah worker dibuat (minggu 3).
	apperr.TulisJSON(w, http.StatusOK, model.Kesehatan{Status: "ok", Database: "ok", Pekerja: "ok"})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email     string `json:"email"`
		KataSandi string `json:"kata_sandi"`
	}
	if err := bacaJSON(w, r, &in); err != nil {
		h.galat(w, r, err)
		return
	}
	res, err := h.svc.Login(r.Context(), in.Email, in.KataSandi)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, res)
}

func (h *Handler) imporKelompok(w http.ResponseWriter, r *http.Request) {
	const maks = 10 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maks)
	if err := r.ParseMultipartForm(maks); err != nil {
		h.galat(w, r, apperr.ValidasiField("body", "harus multipart/form-data dengan berkas_kelompok dan berkas_anggota"))
		return
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck

	var f apperr.Fields
	bk, _, errK := r.FormFile("berkas_kelompok")
	if errK != nil {
		f.Tambah("berkas_kelompok", "wajib diunggah")
	} else {
		defer bk.Close()
	}
	ba, _, errA := r.FormFile("berkas_anggota")
	if errA != nil {
		f.Tambah("berkas_anggota", "wajib diunggah")
	} else {
		defer ba.Close()
	}
	if f.Ada() {
		h.galat(w, r, apperr.Validasi("", f))
		return
	}
	hasil, err := h.svc.Impor(r.Context(), bk, ba)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusCreated, hasil)
}

func (h *Handler) daftarKelompok(w http.ResponseWriter, r *http.Request) {
	halaman, per, err := paginasi(r)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	res, err := h.svc.DaftarKelompok(r.Context(), principal(r), r.URL.Query().Get("cari"), halaman, per)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, res)
}

func (h *Handler) daftarSprintReview(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.DaftarSprintReview(r.Context(), principal(r), r.PathValue("kode"))
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) catatSprintReview(w http.ResponseWriter, r *http.Request) {
	var in service.InputSprintReview
	if err := bacaJSON(w, r, &in); err != nil {
		h.galat(w, r, err)
		return
	}
	sr, err := h.svc.CatatSprintReview(r.Context(), principal(r), r.PathValue("kode"), in)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusCreated, sr)
}

func (h *Handler) detailBeritaAcara(w http.ResponseWriter, r *http.Request) {
	id, err := idBA(r)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	ba, err := h.svc.DetailBeritaAcara(r.Context(), principal(r), id)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, ba)
}

func (h *Handler) simpanDraf(w http.ResponseWriter, r *http.Request) {
	id, err := idBA(r)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	var in service.InputDraf
	if err := bacaJSON(w, r, &in); err != nil {
		h.galat(w, r, err)
		return
	}
	ba, err := h.svc.SimpanDraf(r.Context(), principal(r), id, in)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, ba)
}

func (h *Handler) ajukan(w http.ResponseWriter, r *http.Request) {
	id, err := idBA(r)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	ba, err := h.svc.Ajukan(r.Context(), principal(r), id)
	if err != nil {
		h.galat(w, r, err)
		return
	}
	apperr.TulisJSON(w, http.StatusOK, ba)
}
