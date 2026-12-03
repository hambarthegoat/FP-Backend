// Package apperr berisi tipe galat aplikasi dan penulisannya ke HTTP
// mengikuti format Kamus Data Bersama: { "error": { "kode", "pesan", "detail" } }.
package apperr

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Error adalah galat yang sudah diketahui status HTTP dan kodenya.
type Error struct {
	Status int
	Kode   string
	Pesan  string
	Detail any
}

func (e *Error) Error() string { return fmt.Sprintf("%d %s: %s", e.Status, e.Kode, e.Pesan) }

// DetailField menyebut field yang bermasalah pada galat 422.
type DetailField struct {
	Field string `json:"field"`
	Pesan string `json:"pesan"`
}

// Fields mengumpulkan galat validasi per field.
type Fields []DetailField

func (f *Fields) Tambah(field, pesan string) {
	*f = append(*f, DetailField{Field: field, Pesan: pesan})
}
func (f Fields) Ada() bool { return len(f) > 0 }

func Baru(status int, kode, pesan string, detail any) *Error {
	return &Error{Status: status, Kode: kode, Pesan: pesan, Detail: detail}
}

// Validasi membuat galat 422 VALIDASI_GAGAL dengan daftar field.
func Validasi(pesan string, f Fields) *Error {
	if pesan == "" {
		pesan = "Isian tidak valid"
	}
	return Baru(http.StatusUnprocessableEntity, "VALIDASI_GAGAL", pesan, []DetailField(f))
}

func ValidasiField(field, pesan string) *Error {
	return Validasi("", Fields{{Field: field, Pesan: pesan}})
}

func TidakTerautentikasi(pesan string) *Error {
	return Baru(http.StatusUnauthorized, "TIDAK_TERAUTENTIKASI", pesan, nil)
}

func Dilarang() *Error {
	return Baru(http.StatusForbidden, "DILARANG", "Anda tidak berhak mengakses data ini", nil)
}

func TidakDitemukan() *Error {
	return Baru(http.StatusNotFound, "TIDAK_DITEMUKAN", "Data tidak ditemukan", nil)
}

func Konflik(kode, pesan string, detail any) *Error {
	return Baru(http.StatusConflict, kode, pesan, detail)
}

type badanGalat struct {
	Error isiGalat `json:"error"`
}

type isiGalat struct {
	Kode   string `json:"kode"`
	Pesan  string `json:"pesan"`
	Detail any    `json:"detail"`
}

// TulisJSON menulis v sebagai JSON dengan status tertentu.
func TulisJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Tulis menulis galat dalam format standar.
func Tulis(w http.ResponseWriter, e *Error) {
	TulisJSON(w, e.Status, badanGalat{Error: isiGalat{Kode: e.Kode, Pesan: e.Pesan, Detail: e.Detail}})
}
