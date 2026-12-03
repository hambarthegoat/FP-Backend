package handler_test

// Tes integrasi HTTP + PostgreSQL. Dijalankan di Docker:
//   docker compose --profile test run --rm test
// Tanpa TEST_DATABASE_URL tes ini dilewati.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/clock"
	"github.com/hambarthegoat/FP-Backend/internal/handler"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
	"github.com/hambarthegoat/FP-Backend/internal/seeding"
	"github.com/hambarthegoat/FP-Backend/internal/service"
	"github.com/hambarthegoat/FP-Backend/internal/token"
	"github.com/hambarthegoat/FP-Backend/migrations"
)

const kataSandiUji = "kata-sandi-uji-123"

var anggotaK01 = []string{"5025990001", "5025990002", "5025990003"}

type env struct {
	t   *testing.T
	srv *httptest.Server
	jam *clock.Fake
	db  *sql.DB
}

func siapkan(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diset; jalankan: docker compose --profile test run --rm test")
	}
	ctx := context.Background()
	db, err := repository.Buka(ctx, url, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrasi(ctx, db, migrations.FS); err != nil {
		t.Fatal(err)
	}

	jam := clock.NewFake(time.Date(2026, 12, 1, 8, 0, 0, 0, service.WIB))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	tok := token.Baru("rahasia-uji-yang-panjangnya-lebih-dari-32-karakter", 24*time.Hour, jam)
	svc := service.Baru(service.Opsi{DB: db, Clock: jam, Token: tok, Log: log, KataSandiImpor: kataSandiUji})
	if err := seeding.Jalankan(ctx, db, svc, kataSandiUji); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler.Baru(svc, tok, log))
	t.Cleanup(srv.Close)
	return &env{t: t, srv: srv, jam: jam, db: db}
}

type respons struct {
	status int
	header http.Header
	body   map[string]any
	raw    string
}

func (r respons) kode() string {
	g, _ := r.body["error"].(map[string]any)
	k, _ := g["kode"].(string)
	return k
}

func (r respons) detailFields() []string {
	g, _ := r.body["error"].(map[string]any)
	d, _ := g["detail"].([]any)
	var out []string
	for _, x := range d {
		if m, ok := x.(map[string]any); ok {
			out = append(out, fmt.Sprint(m["field"]))
		}
	}
	return out
}

func (e *env) kirim(metode, path, tok string, body any) (respons, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return respons{}, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(metode, e.srv.URL+path, r)
	if err != nil {
		return respons{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return e.lakukan(req)
}

func (e *env) lakukan(req *http.Request) (respons, error) {
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return respons{}, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := respons{status: res.StatusCode, header: res.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out, nil
}

func (e *env) panggil(metode, path, tok string, body any) respons {
	e.t.Helper()
	r, err := e.kirim(metode, path, tok, body)
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

func (e *env) harus(r respons, status int, kode string) {
	e.t.Helper()
	if r.status != status || (kode != "" && r.kode() != kode) {
		e.t.Fatalf("mau %d %s, dapat %d: %s", status, kode, r.status, r.raw)
	}
}

func (e *env) login(email string) string {
	e.t.Helper()
	r := e.panggil("POST", "/api/v1/auth/login", "", map[string]string{"email": email, "kata_sandi": kataSandiUji})
	e.harus(r, 200, "")
	return r.body["token"].(string)
}

func emailMhs(nrp string) string { return nrp + "@" + service.DomainEmailMahasiswa }

func (e *env) catatSR(tok, kode string, nomor int, mulai time.Time) respons {
	e.t.Helper()
	return e.panggil("POST", "/api/v1/kelompok/"+kode+"/sprint-review", tok, map[string]any{
		"nomor":              nomor,
		"mulai":              mulai.Format(time.RFC3339),
		"selesai":            mulai.Add(time.Hour).Format(time.RFC3339),
		"tempat_atau_tautan": "https://meet.contoh.test/review",
	})
}

func kehadiran(anggota []string, tanpaMitra bool) []map[string]any {
	var out []map[string]any
	for _, n := range anggota {
		out = append(out, map[string]any{"tipe_peserta": "anggota", "peserta_identitas": n, "nama_peserta": "Anggota " + n, "hadir": true})
	}
	out = append(out, map[string]any{"tipe_peserta": "pembimbing", "peserta_identitas": "DSN01", "nama_peserta": "Dosen Satu", "hadir": true})
	if !tanpaMitra {
		out = append(out, map[string]any{"tipe_peserta": "asdos", "nama_peserta": "Asdos Contoh", "mewakili": "mitra", "hadir": true})
	}
	return out
}

func isiLengkap(versi int) map[string]any {
	return map[string]any{
		"draft_version":             versi,
		"agenda":                    "Demo fitur login dan rencana sprint berikutnya",
		"ringkasan_capaian":         "Login, impor CSV, dan pencatatan sprint review sudah berjalan di lingkungan uji.",
		"rencana_sprint_berikutnya": "Rekap koordinator dan notifikasi pengingat",
		"notulis_nrp":               anggotaK01[0],
		"progres_anggota": []map[string]any{
			{"nrp": anggotaK01[0], "task_selesai": "Halaman login", "task_rencana": "Halaman rekap"},
		},
		"kehadiran": kehadiran(anggotaK01, false),
	}
}

func versiDraf(r respons) int { return int(r.body["draft_version"].(float64)) }

// ---- tes ----

func TestLoginDanToken(t *testing.T) {
	e := siapkan(t)

	r := e.panggil("POST", "/api/v1/auth/login", "", map[string]string{"email": "Koordinator@Contoh.ac.id", "kata_sandi": kataSandiUji})
	e.harus(r, 200, "")
	if p := r.body["pengguna"].(map[string]any); p["peran"] != "koordinator" {
		t.Fatalf("peran = %v", p["peran"])
	}
	if _, ada := r.body["pengguna"].(map[string]any)["password_hash"]; ada || strings.Contains(r.raw, "$2a$") {
		t.Fatal("respons login tidak boleh memuat hash kata sandi")
	}

	e.harus(e.panggil("POST", "/api/v1/auth/login", "", map[string]string{"email": "koordinator@contoh.ac.id", "kata_sandi": "salah-salah"}), 401, "KREDENSIAL_SALAH")
	e.harus(e.panggil("POST", "/api/v1/auth/login", "", map[string]string{"email": "tidak.ada@contoh.ac.id", "kata_sandi": "salah-salah"}), 401, "KREDENSIAL_SALAH")
	e.harus(e.panggil("POST", "/api/v1/auth/login", "", map[string]string{}), 422, "VALIDASI_GAGAL")

	e.harus(e.panggil("GET", "/api/v1/kelompok", "", nil), 401, "TIDAK_TERAUTENTIKASI")
	e.harus(e.panggil("GET", "/api/v1/kelompok", "token.palsu.sekali", nil), 401, "TIDAK_TERAUTENTIKASI")
}

func TestHealthzDanRequestID(t *testing.T) {
	e := siapkan(t)
	r := e.panggil("GET", "/healthz", "", nil)
	e.harus(r, 200, "")
	if r.body["status"] != "ok" || r.body["database"] != "ok" {
		t.Fatalf("healthz = %s", r.raw)
	}
	if r.header.Get("X-Request-ID") == "" {
		t.Fatal("X-Request-ID harus ada di respons")
	}
	req, _ := http.NewRequest("GET", e.srv.URL+"/healthz", nil)
	req.Header.Set("X-Request-ID", "uji-123")
	r2, _ := e.lakukan(req)
	if r2.header.Get("X-Request-ID") != "uji-123" {
		t.Fatal("X-Request-ID dari klien harus diteruskan")
	}
}

func TestDaftarKelompokSesuaiPeran(t *testing.T) {
	e := siapkan(t)
	kasus := []struct {
		email string
		kode  []string
	}{
		{"koordinator@contoh.ac.id", []string{"K01", "K02"}},
		{emailMhs("5025990001"), []string{"K01"}},
		{"dosen.dua@contoh.ac.id", []string{"K02"}},
		{"mentor.alfa@contoh.co.id", []string{"K01"}},
	}
	for _, k := range kasus {
		r := e.panggil("GET", "/api/v1/kelompok", e.login(k.email), nil)
		e.harus(r, 200, "")
		data := r.body["data"].([]any)
		var got []string
		for _, d := range data {
			got = append(got, d.(map[string]any)["kode_kelompok"].(string))
		}
		if strings.Join(got, ",") != strings.Join(k.kode, ",") {
			t.Errorf("%s melihat %v, mau %v", k.email, got, k.kode)
		}
	}
	r := e.panggil("GET", "/api/v1/kelompok?cari=beta", e.login("koordinator@contoh.ac.id"), nil)
	if r.body["total"].(float64) != 1 {
		t.Fatalf("filter cari: %s", r.raw)
	}
}

// AC-1: review 3 sebelum 2 → 422; nomor yang sudah ada → 409.
func TestNomorSprintReviewBerurutan(t *testing.T) {
	e := siapkan(t)
	mhs := e.login(emailMhs("5025990001"))
	mulai := time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB)

	e.harus(e.catatSR(mhs, "K01", 2, mulai), 422, "NOMOR_TIDAK_BERURUTAN")
	r := e.catatSR(mhs, "K01", 1, mulai)
	e.harus(r, 201, "")
	if r.body["status_berita_acara"] != "draf" || r.body["berita_acara_id"] == "" {
		t.Fatalf("berita acara draf harus dibuat otomatis: %s", r.raw)
	}
	e.harus(e.catatSR(mhs, "K01", 1, mulai), 409, "REVIEW_SUDAH_ADA")
	e.harus(e.catatSR(mhs, "K01", 3, mulai), 422, "NOMOR_TIDAK_BERURUTAN")

	koor := e.login("koordinator@contoh.ac.id")
	e.harus(e.catatSR(koor, "K01", 2, mulai.AddDate(0, 0, 14)), 201, "")

	// Peran dan kepemilikan.
	e.harus(e.catatSR(e.login(emailMhs("5025990011")), "K01", 3, mulai), 403, "DILARANG")
	e.harus(e.catatSR(e.login("dosen.satu@contoh.ac.id"), "K01", 3, mulai), 403, "DILARANG")
	e.harus(e.catatSR(koor, "K99", 1, mulai), 404, "TIDAK_DITEMUKAN")

	r = e.panggil("GET", "/api/v1/kelompok/K01/sprint-review", mhs, nil)
	e.harus(r, 200, "")
	if n := len(r.body["data"].([]any)); n != 2 {
		t.Fatalf("jumlah sprint review = %d", n)
	}
}

// AC-8: pembimbing/mitra/mahasiswa kelompok lain → 403.
func TestAksesLintasKelompok(t *testing.T) {
	e := siapkan(t)
	r := e.catatSR(e.login(emailMhs("5025990001")), "K01", 1, time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB))
	e.harus(r, 201, "")
	path := "/api/v1/berita-acara/" + r.body["berita_acara_id"].(string)

	kasus := map[string]int{
		"dosen.dua@contoh.ac.id":   403,
		"mentor.beta@contoh.co.id": 403,
		emailMhs("5025990011"):     403,
		"dosen.satu@contoh.ac.id":  200,
		"mentor.alfa@contoh.co.id": 200,
		"koordinator@contoh.ac.id": 200,
		emailMhs("5025990002"):     200,
	}
	for email, mau := range kasus {
		if got := e.panggil("GET", path, e.login(email), nil); got.status != mau {
			t.Errorf("%s: status %d, mau %d", email, got.status, mau)
		}
	}
	e.harus(e.panggil("GET", "/api/v1/kelompok/K01/sprint-review", e.login("dosen.dua@contoh.ac.id"), nil), 403, "DILARANG")
	e.harus(e.panggil("PUT", path, e.login(emailMhs("5025990011")), isiLengkap(1)), 403, "DILARANG")
	e.harus(e.panggil("PUT", path, e.login("dosen.satu@contoh.ac.id"), isiLengkap(1)), 403, "DILARANG")
	e.harus(e.panggil("GET", "/api/v1/berita-acara/bukan-uuid", e.login("koordinator@contoh.ac.id"), nil), 404, "TIDAK_DITEMUKAN")
	e.harus(e.panggil("GET", "/api/v1/berita-acara/00000000-0000-0000-0000-000000000000", e.login("koordinator@contoh.ac.id"), nil), 404, "TIDAK_DITEMUKAN")
}

// AC-6: dua anggota menyimpan draf bersamaan dengan versi yang sama → tepat satu berhasil.
func TestSimpanDrafBersamaan(t *testing.T) {
	e := siapkan(t)
	r := e.catatSR(e.login(emailMhs("5025990001")), "K01", 1, time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB))
	path := "/api/v1/berita-acara/" + r.body["berita_acara_id"].(string)
	tokA, tokB := e.login(emailMhs("5025990001")), e.login(emailMhs("5025990002"))

	versi := 1
	for putaran := 0; putaran < 10; putaran++ {
		var wg sync.WaitGroup
		mulai := make(chan struct{})
		hasil := make([]respons, 2)
		galat := make([]error, 2)
		for i, tok := range []string{tokA, tokB} {
			wg.Add(1)
			go func(i int, tok string) {
				defer wg.Done()
				<-mulai
				body := map[string]any{"draft_version": versi, "kendala": fmt.Sprintf("ditulis oleh %d pada putaran %d", i, putaran)}
				hasil[i], galat[i] = e.kirim("PUT", path, tok, body)
			}(i, tok)
		}
		close(mulai)
		wg.Wait()

		sukses, konflik := 0, 0
		for i, h := range hasil {
			if galat[i] != nil {
				t.Fatal(galat[i])
			}
			switch {
			case h.status == 200:
				sukses++
				if versiDraf(h) != versi+1 {
					t.Fatalf("draft_version baru = %d, mau %d", versiDraf(h), versi+1)
				}
			case h.status == 409 && h.kode() == "DRAF_BERUBAH":
				konflik++
			default:
				t.Fatalf("status tak terduga %d: %s", h.status, h.raw)
			}
		}
		if sukses != 1 || konflik != 1 {
			t.Fatalf("putaran %d: sukses=%d konflik=%d, mau tepat 1 dan 1", putaran, sukses, konflik)
		}
		versi++
	}

	// Versi basi tetap ditolak dan detail menyebut versi terbaru.
	r = e.panggil("PUT", path, tokA, map[string]any{"draft_version": 1, "kendala": "basi"})
	e.harus(r, 409, "DRAF_BERUBAH")
	if !strings.Contains(r.raw, fmt.Sprintf(`"draft_version_terbaru":%d`, versi)) {
		t.Fatalf("detail harus memuat versi terbaru: %s", r.raw)
	}
}

// AC-2, AC-3, AC-5: syarat pengajuan, penguncian, dan arsip versi.
func TestAlurPengajuan(t *testing.T) {
	e := siapkan(t)
	mhs := e.login(emailMhs("5025990001"))
	r := e.catatSR(mhs, "K01", 1, time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB))
	baID := r.body["berita_acara_id"].(string)
	path := "/api/v1/berita-acara/" + baID

	// Tidak hadir tanpa keterangan ditolak saat menyimpan draf.
	salah := isiLengkap(1)
	salah["kehadiran"] = []map[string]any{{"tipe_peserta": "anggota", "peserta_identitas": anggotaK01[0], "nama_peserta": "A", "hadir": false}}
	r = e.panggil("PUT", path, mhs, salah)
	e.harus(r, 422, "VALIDASI_GAGAL")
	if !strings.Contains(strings.Join(r.detailFields(), ","), "kehadiran[0].keterangan") {
		t.Fatalf("detail: %s", r.raw)
	}

	r = e.panggil("PUT", path, mhs, isiLengkap(1))
	e.harus(r, 200, "")
	if versiDraf(r) != 2 {
		t.Fatalf("draft_version = %d", versiDraf(r))
	}

	// AC-2: jam 08.00, review mulai 09.00.
	e.harus(e.panggil("POST", path+"/ajukan", mhs, nil), 422, "REVIEW_BELUM_BERLANGSUNG")
	e.jam.Set(time.Date(2026, 12, 1, 10, 30, 0, 0, service.WIB))

	// AC-3: capaian 20 karakter dan mitra belum tercatat.
	kurang := isiLengkap(2)
	kurang["ringkasan_capaian"] = strings.Repeat("x", 20)
	kurang["kehadiran"] = kehadiran(anggotaK01, true)
	e.harus(e.panggil("PUT", path, mhs, kurang), 200, "")
	r = e.panggil("POST", path+"/ajukan", mhs, nil)
	e.harus(r, 422, "VALIDASI_GAGAL")
	fields := strings.Join(r.detailFields(), ",")
	if !strings.Contains(fields, "ringkasan_capaian") || !strings.Contains(fields, "kehadiran") {
		t.Fatalf("detail harus menyebut ringkasan_capaian dan kehadiran: %s", r.raw)
	}
	if !strings.Contains(r.raw, "mitra") {
		t.Fatalf("pesan harus menyebut kehadiran mitra: %s", r.raw)
	}

	e.harus(e.panggil("PUT", path, mhs, isiLengkap(3)), 200, "")
	r = e.panggil("POST", path+"/ajukan", mhs, nil)
	e.harus(r, 200, "")
	if r.body["status"] != "diajukan" {
		t.Fatalf("status = %v", r.body["status"])
	}

	// AC-5: setelah diajukan, isi terkunci.
	e.harus(e.panggil("PUT", path, mhs, isiLengkap(4)), 409, "BA_TERKUNCI")
	e.harus(e.panggil("POST", path+"/ajukan", mhs, nil), 409, "TRANSISI_TIDAK_SAH")
	e.harus(e.panggil("POST", path+"/ajukan", e.login("koordinator@contoh.ac.id"), nil), 403, "DILARANG")

	// Arsip versi dan riwayat tercatat dalam transaksi yang sama.
	var nVersi, nRiwayat int
	var snapshot string
	ctx := context.Background()
	if err := e.db.QueryRowContext(ctx, `SELECT count(*), max(snapshot_json::text) FROM versi_berita_acara WHERE berita_acara_id = $1`, baID).Scan(&nVersi, &snapshot); err != nil {
		t.Fatal(err)
	}
	if err := e.db.QueryRowContext(ctx, `SELECT count(*) FROM riwayat_berita_acara WHERE berita_acara_id = $1`, baID).Scan(&nRiwayat); err != nil {
		t.Fatal(err)
	}
	if nVersi != 1 || nRiwayat != 2 {
		t.Fatalf("versi=%d riwayat=%d, mau 1 dan 2", nVersi, nRiwayat)
	}
	if !strings.Contains(snapshot, "Login, impor CSV") || !strings.Contains(snapshot, "Asdos Contoh") {
		t.Fatalf("snapshot tidak lengkap: %s", snapshot)
	}

	// Arsip versi tidak dapat diubah walau lewat SQL langsung.
	if _, err := e.db.ExecContext(ctx, `UPDATE versi_berita_acara SET versi = 9 WHERE berita_acara_id = $1`, baID); err == nil {
		t.Fatal("arsip versi harus immutable")
	}
	if _, err := e.db.ExecContext(ctx, `DELETE FROM riwayat_berita_acara WHERE berita_acara_id = $1`, baID); err == nil {
		t.Fatal("riwayat harus append-only")
	}
}

// Pengajuan bersamaan: tepat satu berhasil, arsip versi tidak ganda.
func TestAjukanBersamaan(t *testing.T) {
	e := siapkan(t)
	e.jam.Set(time.Date(2026, 12, 1, 10, 30, 0, 0, service.WIB))
	mhs := e.login(emailMhs("5025990001"))
	r := e.catatSR(mhs, "K01", 1, time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB))
	baID := r.body["berita_acara_id"].(string)
	path := "/api/v1/berita-acara/" + baID
	e.harus(e.panggil("PUT", path, mhs, isiLengkap(1)), 200, "")

	const n = 5
	var wg sync.WaitGroup
	mulai := make(chan struct{})
	status := make([]int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-mulai
			res, err := e.kirim("POST", path+"/ajukan", mhs, nil)
			if err == nil {
				status[i] = res.status
			}
		}(i)
	}
	close(mulai)
	wg.Wait()

	sukses := 0
	for _, s := range status {
		switch s {
		case 200:
			sukses++
		case 409:
		default:
			t.Fatalf("status tak terduga: %v", status)
		}
	}
	var nVersi int
	_ = e.db.QueryRow(`SELECT count(*) FROM versi_berita_acara WHERE berita_acara_id = $1`, baID).Scan(&nVersi)
	if sukses != 1 || nVersi != 1 {
		t.Fatalf("sukses=%d versi=%d, mau 1 dan 1 (status %v)", sukses, nVersi, status)
	}
}

// AC-4: BA review ke-2 tidak dapat diajukan selama tindak lanjut review ke-1 belum ditinjau.
func TestTindakLanjutBelumDitinjau(t *testing.T) {
	e := siapkan(t)
	ctx := context.Background()
	mhs := e.login(emailMhs("5025990001"))

	e.jam.Set(time.Date(2026, 12, 1, 10, 30, 0, 0, service.WIB))
	r := e.catatSR(mhs, "K01", 1, time.Date(2026, 12, 1, 9, 0, 0, 0, service.WIB))
	ba1 := r.body["berita_acara_id"].(string)
	e.harus(e.panggil("PUT", "/api/v1/berita-acara/"+ba1, mhs, isiLengkap(1)), 200, "")
	e.harus(e.panggil("POST", "/api/v1/berita-acara/"+ba1+"/ajukan", mhs, nil), 200, "")

	// Endpoint tindak lanjut (M4-04) dibuat minggu 3; untuk tes ini disisipkan langsung.
	var tlID string
	if err := e.db.QueryRowContext(ctx,
		`INSERT INTO tindak_lanjut (berita_acara_id, deskripsi, penanggung_jawab_nrp, tenggat)
		 VALUES ($1, 'Perbaiki validasi kehadiran', $2, '2026-12-10') RETURNING id::text`, ba1, anggotaK01[1]).Scan(&tlID); err != nil {
		t.Fatal(err)
	}

	// Dua minggu kemudian: token lama (24 jam) sudah kedaluwarsa.
	e.jam.Set(time.Date(2026, 12, 15, 10, 30, 0, 0, service.WIB))
	e.harus(e.panggil("GET", "/api/v1/kelompok", mhs, nil), 401, "TIDAK_TERAUTENTIKASI")
	mhs = e.login(emailMhs("5025990001"))
	r = e.catatSR(mhs, "K01", 2, time.Date(2026, 12, 15, 9, 0, 0, 0, service.WIB))
	e.harus(r, 201, "")
	sr2 := r.body["id"].(string)
	ba2 := "/api/v1/berita-acara/" + r.body["berita_acara_id"].(string)
	e.harus(e.panggil("PUT", ba2, mhs, isiLengkap(1)), 200, "")

	r = e.panggil("GET", ba2, mhs, nil)
	perlu := r.body["tindak_lanjut_perlu_ditinjau"].([]any)
	if len(perlu) != 1 || !perlu[0].(map[string]any)["terlambat"].(bool) {
		t.Fatalf("tindak lanjut perlu ditinjau (dan terlambat): %s", r.raw)
	}

	r = e.panggil("POST", ba2+"/ajukan", mhs, nil)
	e.harus(r, 409, "TINDAK_LANJUT_BELUM_DITINJAU")
	if !strings.Contains(r.raw, tlID) {
		t.Fatalf("detail harus memuat id tindak lanjut: %s", r.raw)
	}

	if _, err := e.db.ExecContext(ctx, `UPDATE tindak_lanjut SET ditinjau_pada_review_id = $1, catatan_status = 'menunggu data mitra' WHERE id = $2`, sr2, tlID); err != nil {
		t.Fatal(err)
	}
	e.harus(e.panggil("POST", ba2+"/ajukan", mhs, nil), 200, "")
}

func multipartCSV(t *testing.T, berkas map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for nama, isi := range berkas {
		fw, err := w.CreateFormFile(nama, nama+".csv")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte(isi))
	}
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

func (e *env) impor(tok string, berkas map[string]string) respons {
	e.t.Helper()
	body, ct := multipartCSV(e.t, berkas)
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/kelompok/impor", body)
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Authorization", "Bearer "+tok)
	r, err := e.lakukan(req)
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

// M4-01: impor CSV oleh koordinator; baris gagal dilaporkan tanpa membatalkan baris lain.
func TestImporCSV(t *testing.T) {
	e := siapkan(t)
	koor := e.login("koordinator@contoh.ac.id")

	r := e.impor(koor, map[string]string{
		"berkas_kelompok": "\ufeffkode_kelompok,nama,pembimbing,kode_proyek,nama_proyek,mitra_perusahaan,mentor_industri,email_mitra\n" +
			"K03,Tim Gama,DSN01,P03,Sistem Peminjaman Alat,PT Contoh Gama,Gita Mentor,mentor.gama@contoh.co.id\n" +
			"K04,Tim Delta,DSN99,P04,Proyek Delta,,,\n",
		"berkas_anggota": "kode_kelompok,nrp,nama\n" +
			"K03,5025990021,Hana Contoh\n" +
			"K03,5025990022,Indra Contoh\n" +
			"K99,5025990023,Joko Contoh\n" +
			"K03,5025990001,Rina Contoh\n",
	})
	e.harus(r, 201, "")
	if r.body["diproses"].(float64) != 6 || r.body["berhasil"].(float64) != 3 || len(r.body["gagal"].([]any)) != 3 {
		t.Fatalf("hasil impor: %s", r.raw)
	}
	for _, alasan := range []string{"pembimbing DSN99 tidak terdaftar", "kode_kelompok K99 tidak ada", "sudah terdaftar di kelompok K01"} {
		if !strings.Contains(r.raw, alasan) {
			t.Errorf("alasan %q tidak dilaporkan: %s", alasan, r.raw)
		}
	}

	// Akun hasil impor dapat login dengan kata sandi awal dan hanya melihat kelompoknya.
	r = e.panggil("GET", "/api/v1/kelompok", e.login(emailMhs("5025990021")), nil)
	if r.body["total"].(float64) != 1 || !strings.Contains(r.raw, `"K03"`) || !strings.Contains(r.raw, "Indra Contoh") {
		t.Fatalf("mahasiswa impor: %s", r.raw)
	}
	r = e.panggil("GET", "/api/v1/kelompok", e.login("mentor.gama@contoh.co.id"), nil)
	if r.body["total"].(float64) != 1 {
		t.Fatalf("mitra baru: %s", r.raw)
	}

	// Impor ulang aman (idempoten).
	e.harus(e.impor(koor, map[string]string{
		"berkas_kelompok": "kode_kelompok,nama,pembimbing,kode_proyek,nama_proyek\nK03,Tim Gama,DSN01,P03,Sistem Peminjaman Alat\n",
		"berkas_anggota":  "kode_kelompok,nrp,nama\nK03,5025990021,Hana Contoh\n",
	}), 201, "")

	e.harus(e.impor(e.login(emailMhs("5025990001")), map[string]string{"berkas_kelompok": "x", "berkas_anggota": "x"}), 403, "DILARANG")
	e.harus(e.impor(koor, map[string]string{
		"berkas_kelompok": "kode_kelompok,nama\nK05,Tim\n",
		"berkas_anggota":  "kode_kelompok,nrp,nama\n",
	}), 422, "FORMAT_CSV_SALAH")
	e.harus(e.impor(koor, map[string]string{"berkas_kelompok": "kode_kelompok\n"}), 422, "VALIDASI_GAGAL")
}
