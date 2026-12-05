// Package config memuat konfigurasi dari variabel lingkungan.
// Rahasia (JWT_SECRET, kata sandi DB) hanya datang dari env, tidak pernah dari kode.
package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppPort            string
	DatabaseURL        string
	JWTSecret          string
	JWTExpiry          time.Duration
	LogLevel           slog.Level
	ImporKataSandiAwal string
}

func Muat() (Config, error) {
	var c Config
	var masalah []string

	c.AppPort = ambil("APP_PORT", "8107")
	c.DatabaseURL = os.Getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		masalah = append(masalah, "DATABASE_URL wajib diisi")
	}
	c.JWTSecret = os.Getenv("JWT_SECRET")
	if len(c.JWTSecret) < 32 {
		masalah = append(masalah, "JWT_SECRET minimal 32 karakter")
	}
	jam, err := strconv.Atoi(ambil("JWT_EXPIRY_HOURS", "24"))
	if err != nil || jam <= 0 {
		masalah = append(masalah, "JWT_EXPIRY_HOURS harus bilangan bulat positif")
	}
	c.JWTExpiry = time.Duration(jam) * time.Hour
	if err := c.LogLevel.UnmarshalText([]byte(ambil("LOG_LEVEL", "info"))); err != nil {
		masalah = append(masalah, "LOG_LEVEL harus debug, info, warn, atau error")
	}
	c.ImporKataSandiAwal = os.Getenv("IMPOR_KATA_SANDI_AWAL")
	if len(c.ImporKataSandiAwal) < 8 {
		masalah = append(masalah, "IMPOR_KATA_SANDI_AWAL minimal 8 karakter")
	}

	if len(masalah) > 0 {
		return c, errors.New("konfigurasi tidak valid: " + strings.Join(masalah, "; "))
	}
	return c, nil
}

func ambil(kunci, bawaan string) string {
	if v := strings.TrimSpace(os.Getenv(kunci)); v != "" {
		return v
	}
	return bawaan
}
