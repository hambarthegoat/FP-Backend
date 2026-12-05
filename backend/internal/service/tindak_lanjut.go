package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
)

// ---- tindak lanjut (M4-04) ----

var statusTindakLanjutSah = map[string]bool{"terbuka": true, "selesai": true, "dibatalkan": true}

var polaUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type InputTindakLanjutBaru struct {
	Deskripsi          string `json:"deskripsi"`
	PenanggungJawabNRP string `json:"penanggung_jawab_nrp"`
	Tenggat            string `json:"tenggat"`
}

// InputPerbaruiTindakLanjut: catatan_status dan ditinjau_pada_review_id bernilai nil tidak diubah.
type InputPerbaruiTindakLanjut struct {
	Status               string  `json:"status"`
	CatatanStatus        *string `json:"catatan_status"`
	DitinjauPadaReviewID *string `json:"ditinjau_pada_review_id"`
}

// ValidasiTindakLanjutBaru (proposal E6): penanggung jawab harus anggota kelompok dan
// tenggat tidak boleh sebelum tanggal review.
func ValidasiTindakLanjutBaru(in InputTindakLanjutBaru, anggota []string, tanggalReview string) apperr.Fields {
	var f apperr.Fields
	if d := strings.TrimSpace(in.Deskripsi); d == "" {
		f.Tambah("deskripsi", "wajib diisi")
	} else if utf8.RuneCountInString(d) > MaksPanjangTeks {
		f.Tambah("deskripsi", fmt.Sprintf("maksimal %d karakter", MaksPanjangTeks))
	}

	nrp := strings.TrimSpace(in.PenanggungJawabNRP)
	sah := false
	for _, n := range anggota {
		sah = sah || n == nrp
	}
	if nrp == "" {
		f.Tambah("penanggung_jawab_nrp", "wajib diisi")
	} else if !sah {
		f.Tambah("penanggung_jawab_nrp", "bukan anggota kelompok")
	}

	if in.Tenggat == "" {
		f.Tambah("tenggat", "wajib diisi")
	} else if _, err := time.Parse(time.DateOnly, in.Tenggat); err != nil {
		f.Tambah("tenggat", "format harus YYYY-MM-DD")
	} else if in.Tenggat < tanggalReview {
		f.Tambah("tenggat", "tidak boleh sebelum tanggal review ("+tanggalReview+")")
	}
	return f
}

// ValidasiPerbaruiTindakLanjut memeriksa format isian. Bila tindak lanjut ditinjau dan
// tetap terbuka, catatan_status wajib diisi (openapi PerbaruiTindakLanjut).
func ValidasiPerbaruiTindakLanjut(in InputPerbaruiTindakLanjut) apperr.Fields {
	var f apperr.Fields
	if !statusTindakLanjutSah[in.Status] {
		f.Tambah("status", "harus terbuka, selesai, atau dibatalkan")
	}
	catatan := strings.TrimSpace(deref(in.CatatanStatus))
	if utf8.RuneCountInString(catatan) > MaksPanjangTeks {
		f.Tambah("catatan_status", fmt.Sprintf("maksimal %d karakter", MaksPanjangTeks))
	}
	if in.DitinjauPadaReviewID != nil {
		if !polaUUID.MatchString(*in.DitinjauPadaReviewID) {
			f.Tambah("ditinjau_pada_review_id", "harus UUID sprint review")
		} else if in.Status == "terbuka" && catatan == "" {
			f.Tambah("catatan_status", "wajib diisi bila tindak lanjut tetap terbuka saat ditinjau")
		}
	}
	return f
}

func (s *Service) TambahTindakLanjut(ctx context.Context, p model.Principal, baID string, in InputTindakLanjutBaru) (model.TindakLanjut, error) {
	_, k, err := s.muatBA(ctx, p, baID)
	if err != nil {
		return model.TindakLanjut{}, err
	}
	if p.Peran != model.PeranMahasiswa {
		return model.TindakLanjut{}, apperr.Dilarang()
	}
	anggota, err := repository.NRPAnggota(ctx, s.db, k.Kode)
	if err != nil {
		return model.TindakLanjut{}, err
	}

	var tlID string
	err = repository.DalamTx(ctx, s.db, func(tx *sql.Tx) error {
		// Baris berita acara dikunci agar tindak lanjut tidak masuk bersamaan dengan pengajuan.
		ba, err := repository.AmbilBeritaAcara(ctx, tx, baID, true)
		if err != nil {
			return err
		}
		if ba.Status != model.StatusDraf {
			return galatTerkunci()
		}
		tanggalReview := ba.Mulai.In(WIB).Format(time.DateOnly)
		if f := ValidasiTindakLanjutBaru(in, anggota, tanggalReview); f.Ada() {
			return apperr.Validasi("", f)
		}
		tlID, err = repository.TambahTindakLanjut(ctx, tx, baID,
			strings.TrimSpace(in.Deskripsi), strings.TrimSpace(in.PenanggungJawabNRP), in.Tenggat)
		return err
	})
	if err != nil {
		return model.TindakLanjut{}, err
	}
	tl, err := repository.AmbilTindakLanjut(ctx, s.db, tlID, s.hariIni(), false)
	return tl.TindakLanjut, err
}

// PerbaruiTindakLanjut mengubah status tindak lanjut, dan sekaligus mencatat peninjauannya
// pada sprint review berikutnya bila ditinjau_pada_review_id diisi (AC-4).
func (s *Service) PerbaruiTindakLanjut(ctx context.Context, p model.Principal, id string, in InputPerbaruiTindakLanjut) (model.TindakLanjut, error) {
	hari := s.hariIni()
	tl, err := repository.AmbilTindakLanjut(ctx, s.db, id, hari, false)
	if errors.Is(err, sql.ErrNoRows) {
		return model.TindakLanjut{}, apperr.TidakDitemukan()
	}
	if err != nil {
		return model.TindakLanjut{}, err
	}
	k, err := s.ambilKelompok(ctx, s.db, tl.KodeKelompok)
	if err != nil {
		return model.TindakLanjut{}, err
	}
	if err := s.bolehBacaKelompok(ctx, s.db, p, k); err != nil {
		return model.TindakLanjut{}, err
	}
	if p.Peran != model.PeranMahasiswa {
		return model.TindakLanjut{}, apperr.Dilarang()
	}

	f := ValidasiPerbaruiTindakLanjut(in)
	if !f.Ada() && in.DitinjauPadaReviewID != nil {
		// Peninjauan hanya sah pada sprint review berikutnya milik kelompok yang sama.
		kode, nomor, err := repository.AmbilKelompokNomorSR(ctx, s.db, *in.DitinjauPadaReviewID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			f.Tambah("ditinjau_pada_review_id", "sprint review tidak ditemukan")
		case err != nil:
			return model.TindakLanjut{}, err
		case kode != tl.KodeKelompok || nomor <= tl.NomorAsal:
			f.Tambah("ditinjau_pada_review_id", "harus sprint review berikutnya dari kelompok yang sama")
		}
	}
	if f.Ada() {
		return model.TindakLanjut{}, apperr.Validasi("", f)
	}

	err = repository.DalamTx(ctx, s.db, func(tx *sql.Tx) error {
		kini, err := repository.AmbilTindakLanjut(ctx, tx, id, hari, true)
		if err != nil {
			return err
		}
		catatan, ditinjau := kini.CatatanStatus, kini.DitinjauPadaReviewID
		if in.CatatanStatus != nil {
			catatan = kosongJadiNil(strings.TrimSpace(*in.CatatanStatus))
		}
		if in.DitinjauPadaReviewID != nil {
			ditinjau = in.DitinjauPadaReviewID
		}
		return repository.PerbaruiTindakLanjut(ctx, tx, id, in.Status, catatan, ditinjau)
	})
	if err != nil {
		return model.TindakLanjut{}, err
	}
	tl, err = repository.AmbilTindakLanjut(ctx, s.db, id, hari, false)
	return tl.TindakLanjut, err
}
