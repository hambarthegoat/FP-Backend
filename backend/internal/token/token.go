// Package token menerbitkan dan memeriksa JWT HS256.
package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/hambarthegoat/FP-Backend/internal/clock"
	"github.com/hambarthegoat/FP-Backend/internal/model"
)

var ErrTidakValid = errors.New("token tidak valid")

type Issuer struct {
	secret []byte
	ttl    time.Duration
	clock  clock.Clock
}

type klaim struct {
	Peran     string `json:"role"`
	NRP       string `json:"nrp,omitempty"`
	KodeDosen string `json:"kode_dosen,omitempty"`
	jwt.RegisteredClaims
}

func Baru(secret string, ttl time.Duration, c clock.Clock) *Issuer {
	return &Issuer{secret: []byte(secret), ttl: ttl, clock: c}
}

// Terbitkan membuat token untuk principal; mengembalikan token dan waktu kedaluwarsanya.
func (i *Issuer) Terbitkan(p model.Principal) (string, time.Time, error) {
	now := i.clock.Now()
	exp := now.Add(i.ttl).Truncate(time.Second)
	k := klaim{
		Peran:     string(p.Peran),
		NRP:       p.NRP,
		KodeDosen: p.KodeDosen,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   p.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, k).SignedString(i.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return s, exp, nil
}

// Periksa memverifikasi tanda tangan, algoritma, dan masa berlaku token.
func (i *Issuer) Periksa(s string) (model.Principal, error) {
	var k klaim
	_, err := jwt.ParseWithClaims(s, &k,
		func(*jwt.Token) (any, error) { return i.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(i.clock.Now),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return model.Principal{}, ErrTidakValid
	}
	p := model.Principal{UserID: k.Subject, Peran: model.Peran(k.Peran), NRP: k.NRP, KodeDosen: k.KodeDosen}
	if p.UserID == "" || !p.Peran.Valid() {
		return model.Principal{}, ErrTidakValid
	}
	return p, nil
}
