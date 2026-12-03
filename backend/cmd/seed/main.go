// Command seed menjalankan migrasi lalu mengisi data fiktif. Aman dijalankan berulang.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/repository"
	"github.com/hambarthegoat/FP-Backend/internal/seeding"
	"github.com/hambarthegoat/FP-Backend/internal/service"
	"github.com/hambarthegoat/FP-Backend/migrations"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	url := os.Getenv("DATABASE_URL")
	kataSandi := os.Getenv("IMPOR_KATA_SANDI_AWAL")
	if url == "" || len(kataSandi) < 8 {
		log.Error("konfigurasi_gagal", slog.String("error", "DATABASE_URL dan IMPOR_KATA_SANDI_AWAL (min 8 karakter) wajib diisi"))
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	db, err := repository.Buka(ctx, url, 60*time.Second)
	if err != nil {
		log.Error("database_gagal", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	if err := repository.Migrasi(ctx, db, migrations.FS); err != nil {
		log.Error("migrasi_gagal", slog.String("error", err.Error()))
		os.Exit(1)
	}
	svc := service.Baru(service.Opsi{DB: db, Log: log, KataSandiImpor: kataSandi})
	if err := seeding.Jalankan(ctx, db, svc, kataSandi); err != nil {
		log.Error("seed_gagal", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("seed_selesai")
}
