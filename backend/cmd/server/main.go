// Command server menjalankan HTTP API Modul 4.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/clock"
	"github.com/hambarthegoat/FP-Backend/internal/config"
	"github.com/hambarthegoat/FP-Backend/internal/handler"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
	"github.com/hambarthegoat/FP-Backend/internal/service"
	"github.com/hambarthegoat/FP-Backend/internal/token"
	"github.com/hambarthegoat/FP-Backend/migrations"
)

func main() {
	// Dipakai healthcheck Docker (image distroless tidak punya curl/wget).
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		os.Exit(cekKesehatan())
	}
	os.Exit(jalankan())
}

func jalankan() int {
	cfg, err := config.Muat()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	if err != nil {
		log.Error("konfigurasi_gagal", slog.String("error", err.Error()))
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := repository.Buka(ctx, cfg.DatabaseURL, 60*time.Second)
	if err != nil {
		log.Error("database_gagal", slog.String("error", err.Error()))
		return 1
	}
	defer db.Close()

	if err := repository.Migrasi(ctx, db, migrations.FS); err != nil {
		log.Error("migrasi_gagal", slog.String("error", err.Error()))
		return 1
	}
	log.Info("migrasi_selesai")

	jam := clock.Real{}
	tok := token.Baru(cfg.JWTSecret, cfg.JWTExpiry, jam)
	svc := service.Baru(service.Opsi{DB: db, Clock: jam, Token: tok, Log: log, KataSandiImpor: cfg.ImporKataSandiAwal})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           handler.Baru(svc, tok, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	galatServer := make(chan error, 1)
	go func() {
		log.Info("server_mulai", slog.String("alamat", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			galatServer <- err
		}
	}()

	kode := 0
	select {
	case <-ctx.Done():
	case err := <-galatServer:
		log.Error("server_gagal", slog.String("error", err.Error()))
		kode = 1
	}

	// Graceful shutdown: berhenti menerima request baru, tunggu request berjalan selesai.
	log.Info("shutdown_mulai")
	sctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		log.Error("shutdown_gagal", slog.String("error", err.Error()))
		kode = 1
	}
	log.Info("berhenti")
	return kode
}

func cekKesehatan() int {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8107"
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
