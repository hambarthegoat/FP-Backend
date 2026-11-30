// Package seeding mengisi database dengan data fiktif. Aman dijalankan berulang.
package seeding

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
	"github.com/hambarthegoat/FP-Backend/internal/service"
	"github.com/hambarthegoat/FP-Backend/seed"
)

type akun struct {
	email, nama string
	peran       model.Peran
	kodeDosen   string
}

// AkunStaf adalah akun fiktif non-mahasiswa. Mahasiswa dibuat lewat impor CSV seed.
var AkunStaf = []akun{
	{"koordinator@contoh.ac.id", "Koordinator Capstone", model.PeranKoordinator, ""},
	{"dosen.satu@contoh.ac.id", "Dosen Satu", model.PeranDosen, "DSN01"},
	{"dosen.dua@contoh.ac.id", "Dosen Dua", model.PeranDosen, "DSN02"},
	{"mentor.alfa@contoh.co.id", "Budi Mentor", model.PeranMitra, ""},
	{"mentor.beta@contoh.co.id", "Sari Mentor", model.PeranMitra, ""},
}

// Jalankan membuat akun staf lalu mengimpor kelompok dan anggota dari CSV seed.
// Semua akun memakai kataSandi yang sama (kata sandi awal impor).
func Jalankan(ctx context.Context, db *sql.DB, svc *service.Service, kataSandi string) error {
	hash, err := service.HashKataSandi(kataSandi)
	if err != nil {
		return err
	}
	for _, a := range AkunStaf {
		u := repository.UserBaru{Email: a.email, PasswordHash: hash, Nama: a.nama, Peran: string(a.peran)}
		if a.kodeDosen != "" {
			k := a.kodeDosen
			u.KodeDosen = &k
		}
		if err := repository.TambahUserJikaBelumAda(ctx, db, u); err != nil {
			return fmt.Errorf("seed akun %s: %w", a.email, err)
		}
	}

	bk, err := seed.FS.Open("kelompok.csv")
	if err != nil {
		return err
	}
	defer bk.Close()
	ba, err := seed.FS.Open("anggota.csv")
	if err != nil {
		return err
	}
	defer ba.Close()

	hasil, err := svc.Impor(ctx, bk, ba)
	if err != nil {
		return fmt.Errorf("seed impor CSV: %w", err)
	}
	if len(hasil.Gagal) > 0 {
		return fmt.Errorf("seed impor CSV: %d baris gagal, pertama: %+v", len(hasil.Gagal), hasil.Gagal[0])
	}
	return nil
}
