package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/hambarthegoat/FP-Backend/internal/clock"
	"github.com/hambarthegoat/FP-Backend/internal/model"
)

const rahasia = "rahasia-uji-yang-panjangnya-lebih-dari-32-karakter"

func TestTerbitkanDanPeriksa(t *testing.T) {
	jam := clock.NewFake(time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC))
	iss := Baru(rahasia, 24*time.Hour, jam)
	p := model.Principal{UserID: "u-1", Peran: model.PeranMahasiswa, NRP: "5025990001"}

	tok, exp, err := iss.Terbitkan(p)
	if err != nil {
		t.Fatal(err)
	}
	if !exp.Equal(jam.Now().Add(24 * time.Hour)) {
		t.Fatalf("kedaluwarsa = %v", exp)
	}
	got, err := iss.Periksa(tok)
	if err != nil || got != p {
		t.Fatalf("Periksa = %+v, %v", got, err)
	}

	jam.Advance(24*time.Hour + time.Second)
	if _, err := iss.Periksa(tok); err == nil {
		t.Fatal("token kedaluwarsa harus ditolak")
	}
}

func TestTolakTokenPalsu(t *testing.T) {
	jam := clock.NewFake(time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC))
	iss := Baru(rahasia, time.Hour, jam)
	tok, _, _ := iss.Terbitkan(model.Principal{UserID: "u-1", Peran: model.PeranDosen, KodeDosen: "DSN01"})

	lain := Baru(strings.Repeat("x", 40), time.Hour, jam)
	if _, err := lain.Periksa(tok); err == nil {
		t.Fatal("token dengan rahasia lain harus ditolak")
	}

	// Algoritma "none" tidak boleh diterima.
	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"sub": "u-1", "role": "koordinator", "exp": jam.Now().Add(time.Hour).Unix()})
	s, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := iss.Periksa(s); err == nil {
		t.Fatal("alg none harus ditolak")
	}

	// Peran tidak dikenal ditolak walau tanda tangannya sah.
	aneh := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "u-1", "role": "admin", "exp": jam.Now().Add(time.Hour).Unix()})
	s, _ = aneh.SignedString([]byte(rahasia))
	if _, err := iss.Periksa(s); err == nil {
		t.Fatal("peran tidak dikenal harus ditolak")
	}
}
