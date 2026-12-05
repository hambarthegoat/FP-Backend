package service

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/model"
)

const (
	MinRingkasanCapaian = 50
	MinRencanaSprint    = 20
	MaksPanjangTeks     = 10000
)

func panjang(s string) int { return utf8.RuneCountInString(strings.TrimSpace(s)) }

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// CekNomorBaru: nomor sprint review harus terakhir+1. Nomor yang sudah ada → 409,
// nomor yang melompat → 422.
func CekNomorBaru(terakhir, nomor int) error {
	if nomor <= terakhir {
		return apperr.Konflik("REVIEW_SUDAH_ADA", fmt.Sprintf("Sprint review nomor %d sudah tercatat", nomor), nil)
	}
	if nomor != terakhir+1 {
		return apperr.Baru(http.StatusUnprocessableEntity, "NOMOR_TIDAK_BERURUTAN",
			fmt.Sprintf("Nomor berikutnya seharusnya %d", terakhir+1),
			[]apperr.DetailField{{Field: "nomor", Pesan: fmt.Sprintf("harus %d", terakhir+1)}})
	}
	return nil
}

type InputSprintReview struct {
	Nomor            *int       `json:"nomor"`
	Mulai            *time.Time `json:"mulai"`
	Selesai          *time.Time `json:"selesai"`
	TempatAtauTautan string     `json:"tempat_atau_tautan"`
}

func ValidasiSprintReview(in InputSprintReview) apperr.Fields {
	var f apperr.Fields
	if in.Nomor == nil {
		f.Tambah("nomor", "wajib diisi")
	} else if *in.Nomor < 1 {
		f.Tambah("nomor", "minimal 1")
	}
	if in.Mulai == nil {
		f.Tambah("mulai", "wajib diisi")
	}
	if in.Selesai == nil {
		f.Tambah("selesai", "wajib diisi")
	}
	if in.Mulai != nil && in.Selesai != nil && !in.Selesai.After(*in.Mulai) {
		f.Tambah("selesai", "harus setelah waktu mulai")
	}
	if strings.TrimSpace(in.TempatAtauTautan) == "" {
		f.Tambah("tempat_atau_tautan", "wajib diisi")
	} else if panjang(in.TempatAtauTautan) > 500 {
		f.Tambah("tempat_atau_tautan", "maksimal 500 karakter")
	}
	return f
}

var tipePesertaSah = map[string]bool{"anggota": true, "pembimbing": true, "mitra": true, "asdos": true, "tamu": true}

// NormalisasiKehadiran mengubah string kosong menjadi nil agar konsisten dengan constraint DB.
func NormalisasiKehadiran(daftar []model.Kehadiran) []model.Kehadiran {
	out := make([]model.Kehadiran, len(daftar))
	for i, k := range daftar {
		k.TipePeserta = strings.TrimSpace(k.TipePeserta)
		k.NamaPeserta = strings.TrimSpace(k.NamaPeserta)
		for _, p := range []**string{&k.PesertaIdentitas, &k.Mewakili, &k.Keterangan} {
			if *p != nil {
				v := strings.TrimSpace(**p)
				if v == "" {
					*p = nil
				} else {
					*p = &v
				}
			}
		}
		out[i] = k
	}
	return out
}

// ValidasiDraf memeriksa format isi draf. Aturan kelengkapan baru diperiksa saat pengajuan.
// isi.Kehadiran / isi.ProgresAnggota bernilai nil bila tidak dikirim (tidak diubah).
func ValidasiDraf(isi model.IsiBeritaAcara, anggota []string) apperr.Fields {
	var f apperr.Fields
	sah := map[string]bool{}
	for _, n := range anggota {
		sah[n] = true
	}

	for _, t := range []struct{ nama, nilai string }{
		{"agenda", isi.Agenda},
		{"ringkasan_capaian", isi.RingkasanCapaian},
		{"kendala", isi.Kendala},
		{"demo_yang_diperlihatkan", isi.DemoYangDiperlihatkan},
		{"tautan_bukti", isi.TautanBukti},
		{"keputusan", isi.Keputusan},
		{"rencana_sprint_berikutnya", isi.RencanaSprintBerikutnya},
	} {
		if utf8.RuneCountInString(t.nilai) > MaksPanjangTeks {
			f.Tambah(t.nama, fmt.Sprintf("maksimal %d karakter", MaksPanjangTeks))
		}
	}
	if n := deref(isi.NotulisNRP); n != "" && !sah[n] {
		f.Tambah("notulis_nrp", "bukan anggota kelompok")
	}

	sudahP := map[string]bool{}
	for i, p := range isi.ProgresAnggota {
		field := fmt.Sprintf("progres_anggota[%d]", i)
		switch {
		case !sah[p.NRP]:
			f.Tambah(field+".nrp", "bukan anggota kelompok")
		case sudahP[p.NRP]:
			f.Tambah(field+".nrp", "anggota tercatat lebih dari sekali")
		}
		sudahP[p.NRP] = true
		if utf8.RuneCountInString(p.TaskSelesai) > MaksPanjangTeks || utf8.RuneCountInString(p.TaskRencana) > MaksPanjangTeks {
			f.Tambah(field, fmt.Sprintf("task maksimal %d karakter", MaksPanjangTeks))
		}
	}

	sudahK := map[string]bool{}
	for i, k := range isi.Kehadiran {
		field := fmt.Sprintf("kehadiran[%d]", i)
		if !tipePesertaSah[k.TipePeserta] {
			f.Tambah(field+".tipe_peserta", "harus anggota, pembimbing, mitra, asdos, atau tamu")
		}
		if k.NamaPeserta == "" {
			f.Tambah(field+".nama_peserta", "wajib diisi")
		}
		if k.TipePeserta == "anggota" {
			id := deref(k.PesertaIdentitas)
			switch {
			case !sah[id]:
				f.Tambah(field+".peserta_identitas", "harus nrp anggota kelompok")
			case sudahK[id]:
				f.Tambah(field+".peserta_identitas", "anggota tercatat lebih dari sekali")
			}
			sudahK[id] = true
		}
		if k.TipePeserta == "asdos" {
			if m := deref(k.Mewakili); m != "pembimbing" && m != "mitra" {
				f.Tambah(field+".mewakili", "wajib pembimbing atau mitra untuk asdos")
			}
		} else if k.Mewakili != nil {
			f.Tambah(field+".mewakili", "hanya diisi untuk asdos")
		}
		if !k.Hadir && deref(k.Keterangan) == "" {
			f.Tambah(field+".keterangan", "wajib diisi bila tidak hadir")
		}
	}
	return f
}

// ValidasiPengajuan memeriksa syarat pengajuan (proposal E6, AC-2 dan AC-3).
func ValidasiPengajuan(sekarang, mulai time.Time, isi model.IsiBeritaAcara, anggota []string) error {
	if sekarang.Before(mulai) {
		return apperr.Baru(http.StatusUnprocessableEntity, "REVIEW_BELUM_BERLANGSUNG", "Sprint review belum dimulai", nil)
	}
	var f apperr.Fields
	if n := panjang(isi.RingkasanCapaian); n < MinRingkasanCapaian {
		f.Tambah("ringkasan_capaian", fmt.Sprintf("minimal %d karakter (sekarang %d)", MinRingkasanCapaian, n))
	}
	if n := panjang(isi.RencanaSprintBerikutnya); n < MinRencanaSprint {
		f.Tambah("rencana_sprint_berikutnya", fmt.Sprintf("minimal %d karakter (sekarang %d)", MinRencanaSprint, n))
	}

	tercatat := map[string]bool{}
	pembimbingHadir, mitraHadir := false, false
	for _, k := range isi.Kehadiran {
		switch k.TipePeserta {
		case "anggota":
			tercatat[deref(k.PesertaIdentitas)] = true
		case "pembimbing":
			pembimbingHadir = pembimbingHadir || k.Hadir
		case "mitra":
			mitraHadir = mitraHadir || k.Hadir
		case "asdos":
			if k.Hadir {
				switch deref(k.Mewakili) {
				case "pembimbing":
					pembimbingHadir = true
				case "mitra":
					mitraHadir = true
				}
			}
		}
		if !k.Hadir && deref(k.Keterangan) == "" {
			f.Tambah("kehadiran", k.NamaPeserta+" tidak hadir tanpa keterangan")
		}
	}
	for _, n := range anggota {
		if !tercatat[n] {
			f.Tambah("kehadiran", "kehadiran anggota "+n+" belum tercatat")
		}
	}
	if !pembimbingHadir {
		f.Tambah("kehadiran", "kehadiran dosen pembimbing (atau asdos yang mewakili) belum tercatat")
	}
	if !mitraHadir {
		f.Tambah("kehadiran", "kehadiran mitra (atau asdos yang mewakili) belum tercatat")
	}
	if f.Ada() {
		return apperr.Validasi("Berita acara belum lengkap", f)
	}
	return nil
}
