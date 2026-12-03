// Package service memuat seluruh aturan bisnis: validasi, mesin status,
// pemeriksaan kepemilikan data, dan orkestrasi transaksi.
package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/clock"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
	"github.com/hambarthegoat/FP-Backend/internal/token"
)

// WIB dipakai untuk menentukan "hari ini" (tenggat tindak lanjut).
var WIB = time.FixedZone("WIB", 7*60*60)

const BiayaBcrypt = 10

type Opsi struct {
	DB             *sql.DB
	Clock          clock.Clock
	Token          *token.Issuer
	Log            *slog.Logger
	KataSandiImpor string
}

type Service struct {
	db             *sql.DB
	clock          clock.Clock
	token          *token.Issuer
	log            *slog.Logger
	kataSandiImpor string

	hashOnce  sync.Once
	hashImpor string
	hashErr   error
}

func Baru(o Opsi) *Service {
	if o.Clock == nil {
		o.Clock = clock.Real{}
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	return &Service{db: o.DB, clock: o.Clock, token: o.Token, log: o.Log, kataSandiImpor: o.KataSandiImpor}
}

func (s *Service) hariIni() string { return s.clock.Now().In(WIB).Format(time.DateOnly) }

// Kesehatan memeriksa koneksi database dengan batas waktu 2 detik.
func (s *Service) Kesehatan(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.db.PingContext(ctx)
}

func HashKataSandi(kataSandi string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(kataSandi), BiayaBcrypt)
	return string(h), err
}

// hashKataSandiImpor dihitung sekali karena seluruh akun impor memakai kata sandi awal yang sama.
func (s *Service) hashKataSandiImpor() (string, error) {
	s.hashOnce.Do(func() {
		if len(s.kataSandiImpor) < 8 {
			s.hashErr = errors.New("kata sandi awal impor belum dikonfigurasi")
			return
		}
		s.hashImpor, s.hashErr = HashKataSandi(s.kataSandiImpor)
	})
	return s.hashImpor, s.hashErr
}

// bolehBacaKelompok: koordinator semua; dosen hanya bimbingannya; mitra hanya proyeknya;
// mahasiswa hanya kelompoknya sendiri.
func (s *Service) bolehBacaKelompok(ctx context.Context, q repository.DBTX, p model.Principal, k repository.KelompokRow) error {
	switch p.Peran {
	case model.PeranKoordinator:
		return nil
	case model.PeranDosen:
		if p.KodeDosen != "" && k.PembimbingKode == p.KodeDosen {
			return nil
		}
	case model.PeranMitra:
		if k.MitraUserID.Valid && k.MitraUserID.String == p.UserID {
			return nil
		}
	case model.PeranMahasiswa:
		ok, err := repository.AdalahAnggota(ctx, q, k.Kode, p.NRP)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return apperr.Dilarang()
}

func (s *Service) ambilKelompok(ctx context.Context, q repository.DBTX, kode string) (repository.KelompokRow, error) {
	k, err := repository.AmbilKelompok(ctx, q, kode)
	if errors.Is(err, sql.ErrNoRows) {
		return k, apperr.TidakDitemukan()
	}
	return k, err
}

func strPtr(s string) *string { return &s }
