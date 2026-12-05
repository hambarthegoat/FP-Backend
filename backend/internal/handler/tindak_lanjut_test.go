package handler_test

import (
	"strings"
	"testing"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/service"
)

// M4-04: mencatat tindak lanjut (aturan bisnis 9) dan meninjaunya pada review berikutnya.
func TestTindakLanjut(t *testing.T) {
	e := siapkan(t)
	e.jam.Set(time.Date(2026, 12, 1, 10, 30, 0, 0, service.WIB))
	mhs := e.login(emailMhs("5025990001"))
	r := e.catatSR(mhs, "K01", 1, time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB))
	ba1 := "/api/v1/berita-acara/" + r.body["berita_acara_id"].(string)

	baru := func(pj, tenggat string) map[string]any {
		return map[string]any{"deskripsi": "Perbaiki validasi kehadiran", "penanggung_jawab_nrp": pj, "tenggat": tenggat}
	}

	// Penanggung jawab bukan anggota dan tenggat sebelum tanggal review → 422 dengan detail field.
	r = e.panggil("POST", ba1+"/tindak-lanjut", mhs, baru("5025990011", "2026-11-30"))
	e.harus(r, 422, "VALIDASI_GAGAL")
	fields := strings.Join(r.detailFields(), ",")
	if !strings.Contains(fields, "penanggung_jawab_nrp") || !strings.Contains(fields, "tenggat") {
		t.Fatalf("detail harus menyebut penanggung_jawab_nrp dan tenggat: %s", r.raw)
	}

	// Hanya mahasiswa kelompoknya yang boleh menambah.
	e.harus(e.panggil("POST", ba1+"/tindak-lanjut", e.login(emailMhs("5025990011")), baru(anggotaK01[1], "2026-12-10")), 403, "DILARANG")
	e.harus(e.panggil("POST", ba1+"/tindak-lanjut", e.login("koordinator@contoh.ac.id"), baru(anggotaK01[1], "2026-12-10")), 403, "DILARANG")

	r = e.panggil("POST", ba1+"/tindak-lanjut", mhs, baru(anggotaK01[1], "2026-12-10"))
	e.harus(r, 201, "")
	tl := "/api/v1/tindak-lanjut/" + r.body["id"].(string)
	if r.body["status"] != "terbuka" || r.body["penanggung_jawab_nrp"] != anggotaK01[1] || r.body["tenggat"] != "2026-12-10" {
		t.Fatalf("respons tindak lanjut: %s", r.raw)
	}

	// Tindak lanjut ikut tampil di detail berita acara.
	r = e.panggil("GET", ba1, mhs, nil)
	if n := len(r.body["tindak_lanjut"].([]any)); n != 1 {
		t.Fatalf("detail berita acara harus memuat 1 tindak lanjut, dapat %d", n)
	}

	// Setelah diajukan, tindak lanjut baru tidak dapat ditambahkan.
	e.harus(e.panggil("PUT", ba1, mhs, isiLengkap(1)), 200, "")
	e.harus(e.panggil("POST", ba1+"/ajukan", mhs, nil), 200, "")
	e.harus(e.panggil("POST", ba1+"/tindak-lanjut", mhs, baru(anggotaK01[1], "2026-12-10")), 409, "BA_TERKUNCI")

	// Status tetap dapat diperbarui oleh anggota kelompok; galat format → 422.
	e.harus(e.panggil("PATCH", tl, mhs, map[string]any{"status": "ditunda"}), 422, "VALIDASI_GAGAL")
	e.harus(e.panggil("PATCH", tl, e.login(emailMhs("5025990011")), map[string]any{"status": "selesai"}), 403, "DILARANG")
	e.harus(e.panggil("PATCH", "/api/v1/tindak-lanjut/00000000-0000-0000-0000-000000000000", mhs, map[string]any{"status": "selesai"}), 404, "TIDAK_DITEMUKAN")

	// Peninjauan harus memakai sprint review berikutnya dari kelompok yang sama.
	e.jam.Set(time.Date(2026, 12, 15, 10, 30, 0, 0, service.WIB))
	mhs = e.login(emailMhs("5025990001"))
	r = e.catatSR(mhs, "K01", 2, time.Date(2026, 12, 15, 9, 0, 0, 0, service.WIB))
	sr2 := r.body["id"].(string)
	catatan := "Menunggu data dari mitra"

	r = e.panggil("PATCH", tl, mhs, map[string]any{"status": "terbuka", "ditinjau_pada_review_id": sr2})
	e.harus(r, 422, "VALIDASI_GAGAL")
	if !strings.Contains(strings.Join(r.detailFields(), ","), "catatan_status") {
		t.Fatalf("tetap terbuka tanpa catatan harus ditolak: %s", r.raw)
	}
	sr1 := e.panggil("GET", ba1, mhs, nil).body["sprint_review"].(map[string]any)["id"].(string)
	r = e.panggil("PATCH", tl, mhs, map[string]any{"status": "terbuka", "catatan_status": catatan, "ditinjau_pada_review_id": sr1})
	e.harus(r, 422, "VALIDASI_GAGAL")
	if !strings.Contains(strings.Join(r.detailFields(), ","), "ditinjau_pada_review_id") {
		t.Fatalf("review asal tidak boleh dipakai sebagai peninjau: %s", r.raw)
	}

	r = e.panggil("PATCH", tl, mhs, map[string]any{"status": "terbuka", "catatan_status": catatan, "ditinjau_pada_review_id": sr2})
	e.harus(r, 200, "")
	if r.body["ditinjau_pada_review_id"] != sr2 || r.body["catatan_status"] != catatan || r.body["terlambat"] != true {
		t.Fatalf("hasil peninjauan: %s", r.raw)
	}

	// Mengubah status saja tidak menghapus catatan dan peninjauan sebelumnya.
	r = e.panggil("PATCH", tl, mhs, map[string]any{"status": "selesai"})
	e.harus(r, 200, "")
	if r.body["status"] != "selesai" || r.body["ditinjau_pada_review_id"] != sr2 || r.body["catatan_status"] != catatan || r.body["terlambat"] != false {
		t.Fatalf("status saja yang berubah: %s", r.raw)
	}
}
