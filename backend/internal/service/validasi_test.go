package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/clock"
	"github.com/hambarthegoat/FP-Backend/internal/model"
)

func kodeDari(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		t.Fatalf("galat bukan apperr: %v", err)
	}
	return ae.Kode
}

// AC-1: nomor harus berurutan tanpa celah.
func TestCekNomorBaru(t *testing.T) {
	kasus := []struct {
		nama            string
		terakhir, nomor int
		kode            string
	}{
		{"pertama", 0, 1, ""},
		{"berikutnya", 2, 3, ""},
		{"melompat dari kosong", 0, 2, "NOMOR_TIDAK_BERURUTAN"},
		{"review 3 sebelum 2", 1, 3, "NOMOR_TIDAK_BERURUTAN"},
		{"nomor sudah ada", 2, 2, "REVIEW_SUDAH_ADA"},
		{"nomor lama", 3, 1, "REVIEW_SUDAH_ADA"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if got := kodeDari(t, CekNomorBaru(k.terakhir, k.nomor)); got != k.kode {
				t.Fatalf("kode = %q, mau %q", got, k.kode)
			}
		})
	}
}

func TestValidasiSprintReview(t *testing.T) {
	satu := 1
	mulai := time.Date(2026, 12, 1, 9, 0, 0, 0, WIB)
	sebelum := mulai.Add(-time.Hour)
	if f := ValidasiSprintReview(InputSprintReview{Nomor: &satu, Mulai: &mulai, Selesai: &sebelum, TempatAtauTautan: "Lab"}); !adaField(f, "selesai") {
		t.Fatalf("selesai sebelum mulai harus ditolak: %+v", f)
	}
	if f := ValidasiSprintReview(InputSprintReview{}); len(f) != 4 {
		t.Fatalf("input kosong harus 4 galat, dapat %+v", f)
	}
}

func adaField(f apperr.Fields, field string) bool {
	for _, d := range f {
		if d.Field == field {
			return true
		}
	}
	return false
}

func s(v string) *string { return &v }

func kehadiranLengkap(anggota ...string) []model.Kehadiran {
	var out []model.Kehadiran
	for _, n := range anggota {
		out = append(out, model.Kehadiran{TipePeserta: "anggota", PesertaIdentitas: s(n), NamaPeserta: "Anggota " + n, Hadir: true})
	}
	return append(out,
		model.Kehadiran{TipePeserta: "pembimbing", PesertaIdentitas: s("DSN01"), NamaPeserta: "Dosen Satu", Hadir: true},
		model.Kehadiran{TipePeserta: "mitra", NamaPeserta: "Budi Mentor", Hadir: true},
	)
}

func isiLengkap(anggota ...string) model.IsiBeritaAcara {
	return model.IsiBeritaAcara{
		RingkasanCapaian:        strings.Repeat("c", MinRingkasanCapaian),
		RencanaSprintBerikutnya: strings.Repeat("r", MinRencanaSprint),
		Kehadiran:               kehadiranLengkap(anggota...),
	}
}

// AC-2 dan AC-3: syarat pengajuan, waktu disuntik lewat FakeClock.
func TestValidasiPengajuan(t *testing.T) {
	mulai := time.Date(2026, 12, 1, 9, 0, 0, 0, WIB)
	jam := clock.NewFake(mulai.Add(-time.Minute))
	anggota := []string{"001", "002"}

	if got := kodeDari(t, ValidasiPengajuan(jam.Now(), mulai, isiLengkap(anggota...), anggota)); got != "REVIEW_BELUM_BERLANGSUNG" {
		t.Fatalf("sebelum review dimulai: kode = %q", got)
	}
	jam.Advance(2 * time.Minute)

	kasus := []struct {
		nama  string
		ubah  func(*model.IsiBeritaAcara)
		field string
	}{
		{"lengkap", func(*model.IsiBeritaAcara) {}, ""},
		{"capaian 20 karakter", func(i *model.IsiBeritaAcara) { i.RingkasanCapaian = strings.Repeat("c", 20) }, "ringkasan_capaian"},
		{"capaian spasi dihitung setelah trim", func(i *model.IsiBeritaAcara) { i.RingkasanCapaian = "   " + strings.Repeat("c", 49) + "   " }, "ringkasan_capaian"},
		{"rencana pendek", func(i *model.IsiBeritaAcara) { i.RencanaSprintBerikutnya = "singkat" }, "rencana_sprint_berikutnya"},
		{"anggota belum tercatat", func(i *model.IsiBeritaAcara) { i.Kehadiran = i.Kehadiran[1:] }, "kehadiran"},
		{"mitra belum tercatat", func(i *model.IsiBeritaAcara) { i.Kehadiran = i.Kehadiran[:len(i.Kehadiran)-1] }, "kehadiran"},
		{"pembimbing tidak hadir", func(i *model.IsiBeritaAcara) {
			i.Kehadiran[2].Hadir = false
			i.Kehadiran[2].Keterangan = s("sakit")
		}, "kehadiran"},
		{"asdos mewakili pembimbing", func(i *model.IsiBeritaAcara) {
			i.Kehadiran[2] = model.Kehadiran{TipePeserta: "asdos", NamaPeserta: "Asdos A", Mewakili: s("pembimbing"), Hadir: true}
		}, ""},
		{"asdos mewakili mitra", func(i *model.IsiBeritaAcara) {
			i.Kehadiran[3] = model.Kehadiran{TipePeserta: "asdos", NamaPeserta: "Asdos B", Mewakili: s("mitra"), Hadir: true}
		}, ""},
		{"anggota tidak hadir dengan keterangan tetap sah", func(i *model.IsiBeritaAcara) {
			i.Kehadiran[0].Hadir = false
			i.Kehadiran[0].Keterangan = s("izin sakit")
		}, ""},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			isi := isiLengkap(anggota...)
			k.ubah(&isi)
			err := ValidasiPengajuan(jam.Now(), mulai, isi, anggota)
			if k.field == "" {
				if err != nil {
					t.Fatalf("harus lolos, dapat %v", err)
				}
				return
			}
			var ae *apperr.Error
			if !errors.As(err, &ae) || ae.Kode != "VALIDASI_GAGAL" {
				t.Fatalf("harus VALIDASI_GAGAL, dapat %v", err)
			}
			if !adaField(ae.Detail.([]apperr.DetailField), k.field) {
				t.Fatalf("detail harus menyebut %s: %+v", k.field, ae.Detail)
			}
		})
	}
}

func TestValidasiDraf(t *testing.T) {
	anggota := []string{"001", "002"}
	kasus := []struct {
		nama  string
		isi   model.IsiBeritaAcara
		field string
	}{
		{"kosong sah", model.IsiBeritaAcara{}, ""},
		{"notulis bukan anggota", model.IsiBeritaAcara{NotulisNRP: s("999")}, "notulis_nrp"},
		{"progres bukan anggota", model.IsiBeritaAcara{ProgresAnggota: []model.ProgresAnggota{{NRP: "999"}}}, "progres_anggota[0].nrp"},
		{"tipe peserta salah", model.IsiBeritaAcara{Kehadiran: []model.Kehadiran{{TipePeserta: "dekan", NamaPeserta: "X", Hadir: true}}}, "kehadiran[0].tipe_peserta"},
		{"tidak hadir tanpa keterangan", model.IsiBeritaAcara{Kehadiran: []model.Kehadiran{{TipePeserta: "anggota", PesertaIdentitas: s("001"), NamaPeserta: "A", Hadir: false}}}, "kehadiran[0].keterangan"},
		{"asdos tanpa mewakili", model.IsiBeritaAcara{Kehadiran: []model.Kehadiran{{TipePeserta: "asdos", NamaPeserta: "A", Hadir: true}}}, "kehadiran[0].mewakili"},
		{"mewakili untuk non-asdos", model.IsiBeritaAcara{Kehadiran: []model.Kehadiran{{TipePeserta: "tamu", NamaPeserta: "A", Mewakili: s("mitra"), Hadir: true}}}, "kehadiran[0].mewakili"},
		{"anggota ganda", model.IsiBeritaAcara{Kehadiran: []model.Kehadiran{
			{TipePeserta: "anggota", PesertaIdentitas: s("001"), NamaPeserta: "A", Hadir: true},
			{TipePeserta: "anggota", PesertaIdentitas: s("001"), NamaPeserta: "A", Hadir: true},
		}}, "kehadiran[1].peserta_identitas"},
		{"teks terlalu panjang", model.IsiBeritaAcara{Kendala: strings.Repeat("k", MaksPanjangTeks+1)}, "kendala"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			f := ValidasiDraf(k.isi, anggota)
			if k.field == "" {
				if f.Ada() {
					t.Fatalf("harus lolos, dapat %+v", f)
				}
				return
			}
			if !adaField(f, k.field) {
				t.Fatalf("harus menyebut %s, dapat %+v", k.field, f)
			}
		})
	}
}

func TestNormalisasiKehadiran(t *testing.T) {
	out := NormalisasiKehadiran([]model.Kehadiran{{TipePeserta: " tamu ", NamaPeserta: " A ", Mewakili: s(""), Keterangan: s("  ")}})
	if out[0].Mewakili != nil || out[0].Keterangan != nil || out[0].TipePeserta != "tamu" || out[0].NamaPeserta != "A" {
		t.Fatalf("normalisasi salah: %+v", out[0])
	}
}
