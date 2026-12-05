package service

import (
	"strings"
	"testing"
)

// Aturan bisnis 9: penanggung jawab harus anggota kelompok; tenggat tidak boleh sebelum tanggal review.
func TestValidasiTindakLanjutBaru(t *testing.T) {
	anggota := []string{"5025990001", "5025990002"}
	const tanggalReview = "2026-12-01"
	sah := InputTindakLanjutBaru{Deskripsi: "Perbaiki validasi kehadiran", PenanggungJawabNRP: "5025990002", Tenggat: "2026-12-10"}

	kasus := []struct {
		nama  string
		ubah  func(*InputTindakLanjutBaru)
		field string // kosong = harus lolos
	}{
		{"sah", func(*InputTindakLanjutBaru) {}, ""},
		{"tenggat sama dengan tanggal review", func(in *InputTindakLanjutBaru) { in.Tenggat = tanggalReview }, ""},
		{"deskripsi kosong", func(in *InputTindakLanjutBaru) { in.Deskripsi = "   " }, "deskripsi"},
		{"deskripsi terlalu panjang", func(in *InputTindakLanjutBaru) { in.Deskripsi = strings.Repeat("x", MaksPanjangTeks+1) }, "deskripsi"},
		{"penanggung jawab kosong", func(in *InputTindakLanjutBaru) { in.PenanggungJawabNRP = "" }, "penanggung_jawab_nrp"},
		{"penanggung jawab bukan anggota", func(in *InputTindakLanjutBaru) { in.PenanggungJawabNRP = "5025990011" }, "penanggung_jawab_nrp"},
		{"tenggat kosong", func(in *InputTindakLanjutBaru) { in.Tenggat = "" }, "tenggat"},
		{"tenggat format salah", func(in *InputTindakLanjutBaru) { in.Tenggat = "10-12-2026" }, "tenggat"},
		{"tenggat sebelum tanggal review", func(in *InputTindakLanjutBaru) { in.Tenggat = "2026-11-30" }, "tenggat"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			in := sah
			k.ubah(&in)
			f := ValidasiTindakLanjutBaru(in, anggota, tanggalReview)
			if k.field == "" && f.Ada() {
				t.Fatalf("harus lolos, dapat %+v", f)
			}
			if k.field != "" && !adaField(f, k.field) {
				t.Fatalf("harus menolak %s, dapat %+v", k.field, f)
			}
		})
	}
}

func TestValidasiPerbaruiTindakLanjut(t *testing.T) {
	srID := "3f2b8c1e-5d4a-4b7e-9c1d-2a6f8e0b4c3d"
	catatan := "Menunggu data dari mitra"
	kosong := "  "
	bukanUUID := "sprint-2"

	kasus := []struct {
		nama  string
		in    InputPerbaruiTindakLanjut
		field string
	}{
		{"tandai selesai", InputPerbaruiTindakLanjut{Status: "selesai"}, ""},
		{"ditinjau dan selesai tanpa catatan", InputPerbaruiTindakLanjut{Status: "selesai", DitinjauPadaReviewID: &srID}, ""},
		{"ditinjau tetap terbuka dengan catatan", InputPerbaruiTindakLanjut{Status: "terbuka", CatatanStatus: &catatan, DitinjauPadaReviewID: &srID}, ""},
		{"status tidak dikenal", InputPerbaruiTindakLanjut{Status: "ditunda"}, "status"},
		{"status kosong", InputPerbaruiTindakLanjut{}, "status"},
		{"ditinjau tetap terbuka tanpa catatan", InputPerbaruiTindakLanjut{Status: "terbuka", DitinjauPadaReviewID: &srID}, "catatan_status"},
		{"ditinjau tetap terbuka catatan spasi", InputPerbaruiTindakLanjut{Status: "terbuka", CatatanStatus: &kosong, DitinjauPadaReviewID: &srID}, "catatan_status"},
		{"id review bukan UUID", InputPerbaruiTindakLanjut{Status: "selesai", DitinjauPadaReviewID: &bukanUUID}, "ditinjau_pada_review_id"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			f := ValidasiPerbaruiTindakLanjut(k.in)
			if k.field == "" && f.Ada() {
				t.Fatalf("harus lolos, dapat %+v", f)
			}
			if k.field != "" && !adaField(f, k.field) {
				t.Fatalf("harus menolak %s, dapat %+v", k.field, f)
			}
		})
	}
}
