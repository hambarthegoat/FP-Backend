package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
)

// hashPengecoh dipakai saat email tidak terdaftar agar waktu respons login tetap mirip
// (tidak membocorkan apakah email terdaftar).
var hashPengecoh, _ = bcrypt.GenerateFromPassword([]byte("pengecoh-tidak-pernah-dipakai"), BiayaBcrypt)

func galatKredensial() error {
	return apperr.Baru(http.StatusUnauthorized, "KREDENSIAL_SALAH", "Email atau kata sandi salah", nil)
}

func (s *Service) Login(ctx context.Context, email, kataSandi string) (model.LoginResponse, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var f apperr.Fields
	if email == "" {
		f.Tambah("email", "wajib diisi")
	}
	if kataSandi == "" {
		f.Tambah("kata_sandi", "wajib diisi")
	}
	if f.Ada() {
		return model.LoginResponse{}, apperr.Validasi("", f)
	}

	u, err := repository.CariUserByEmail(ctx, s.db, email)
	if errors.Is(err, sql.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(hashPengecoh, []byte(kataSandi))
		return model.LoginResponse{}, galatKredensial()
	}
	if err != nil {
		return model.LoginResponse{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(kataSandi)) != nil {
		return model.LoginResponse{}, galatKredensial()
	}

	p := model.Principal{UserID: u.ID, Peran: model.Peran(u.Peran), NRP: u.NRP.String, KodeDosen: u.KodeDosen.String}
	tok, exp, err := s.token.Terbitkan(p)
	if err != nil {
		return model.LoginResponse{}, err
	}
	return model.LoginResponse{
		Token:           tok,
		KedaluwarsaPada: exp,
		Pengguna: model.Pengguna{
			ID:        u.ID,
			Nama:      u.Nama,
			Email:     u.Email,
			Peran:     p.Peran,
			NRP:       nullStr(u.NRP),
			KodeDosen: nullStr(u.KodeDosen),
		},
	}, nil
}

func nullStr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	return strPtr(ns.String)
}
