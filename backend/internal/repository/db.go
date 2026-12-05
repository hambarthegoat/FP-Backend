// Package repository berisi query SQL berparameter dan manajemen transaksi.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" untuk database/sql
)

// DBTX dipenuhi oleh *sql.DB maupun *sql.Tx.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Buka membuka pool koneksi dan menunggu database siap paling lama tungguMaks.
func Buka(ctx context.Context, url string, tungguMaks time.Duration) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	batas := time.Now().Add(tungguMaks)
	for {
		pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err = db.PingContext(pctx)
		cancel()
		if err == nil {
			return db, nil
		}
		if time.Now().After(batas) {
			_ = db.Close()
			return nil, fmt.Errorf("database tidak dapat dihubungi: %w", err)
		}
		select {
		case <-ctx.Done():
			_ = db.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// DalamTx menjalankan fn dalam satu transaksi; ROLLBACK bila fn gagal atau panic.
func DalamTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// PelanggaranUnik mengembalikan nama constraint bila err adalah unique violation.
func PelanggaranUnik(err error) (string, bool) {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return pg.ConstraintName, true
	}
	return "", false
}

const kunciMigrasi = 7240401

// Migrasi menjalankan berkas *.sql secara berurutan, masing-masing sekali.
// Advisory lock mencegah dua instance menjalankan migrasi bersamaan.
func Migrasi(ctx context.Context, db *sql.DB, berkas fs.FS) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, kunciMigrasi); err != nil {
		return fmt.Errorf("mengunci migrasi: %w", err)
	}
	defer conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, kunciMigrasi) //nolint:errcheck

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		versi TEXT PRIMARY KEY,
		diterapkan_pada TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}

	nama, err := fs.Glob(berkas, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(nama)
	for _, n := range nama {
		versi := strings.TrimSuffix(n, ".sql")
		var sudah bool
		if err := conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE versi = $1)`, versi).Scan(&sudah); err != nil {
			return err
		}
		if sudah {
			continue
		}
		isi, err := fs.ReadFile(berkas, n)
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(isi)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrasi %s: %w", n, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (versi) VALUES ($1)`, versi); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func nullKePtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}
