package repository

import (
	"context"
	"database/sql"
)

type UserRow struct {
	ID           string
	Email        string
	PasswordHash string
	Nama         string
	Peran        string
	NRP          sql.NullString
	KodeDosen    sql.NullString
}

type UserBaru struct {
	Email        string
	PasswordHash string
	Nama         string
	Peran        string
	NRP          *string
	KodeDosen    *string
}

const selectUser = `SELECT id::text, email, password_hash, nama, role, nrp, kode_dosen FROM users `

func scanUser(row *sql.Row) (UserRow, error) {
	var u UserRow
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Nama, &u.Peran, &u.NRP, &u.KodeDosen)
	return u, err
}

func CariUserByEmail(ctx context.Context, q DBTX, email string) (UserRow, error) {
	return scanUser(q.QueryRowContext(ctx, selectUser+`WHERE email = $1`, email))
}

func CariUserByNRP(ctx context.Context, q DBTX, nrp string) (UserRow, error) {
	return scanUser(q.QueryRowContext(ctx, selectUser+`WHERE nrp = $1`, nrp))
}

func CariUserByKodeDosen(ctx context.Context, q DBTX, kode string) (UserRow, error) {
	return scanUser(q.QueryRowContext(ctx, selectUser+`WHERE kode_dosen = $1`, kode))
}

func TambahUser(ctx context.Context, q DBTX, u UserBaru) (string, error) {
	var id string
	err := q.QueryRowContext(ctx,
		`INSERT INTO users (email, password_hash, nama, role, nrp, kode_dosen)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`,
		u.Email, u.PasswordHash, u.Nama, u.Peran, u.NRP, u.KodeDosen).Scan(&id)
	return id, err
}

// TambahUserJikaBelumAda dipakai seed agar aman dijalankan berulang.
func TambahUserJikaBelumAda(ctx context.Context, q DBTX, u UserBaru) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, nama, role, nrp, kode_dosen)
		 VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`,
		u.Email, u.PasswordHash, u.Nama, u.Peran, u.NRP, u.KodeDosen)
	return err
}
