package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hambarthegoat/FP-Backend/internal/model"
)

type KelompokRow struct {
	Kode            string
	Nama            string
	KodeProyek      string
	NamaProyek      string
	MitraPerusahaan sql.NullString
	MentorIndustri  sql.NullString
	PembimbingKode  string
	PembimbingNama  string
	MitraUserID     sql.NullString
	MitraNama       sql.NullString
}

func (k KelompokRow) KeModel(anggota []model.Anggota) model.Kelompok {
	if anggota == nil {
		anggota = []model.Anggota{}
	}
	out := model.Kelompok{
		KodeKelompok:    k.Kode,
		Nama:            k.Nama,
		KodeProyek:      k.KodeProyek,
		NamaProyek:      k.NamaProyek,
		MitraPerusahaan: nullKePtr(k.MitraPerusahaan),
		MentorIndustri:  nullKePtr(k.MentorIndustri),
		Pembimbing:      model.Pembimbing{KodeDosen: k.PembimbingKode, Nama: k.PembimbingNama},
		Anggota:         anggota,
	}
	if k.MitraUserID.Valid {
		out.Mitra = &model.MitraRingkas{ID: k.MitraUserID.String, Nama: k.MitraNama.String}
	}
	return out
}

func (k KelompokRow) Identitas() model.Identitas {
	return model.Identitas{
		NamaProyek:      k.NamaProyek,
		NamaTim:         k.Nama,
		MitraPerusahaan: nullKePtr(k.MitraPerusahaan),
		MentorIndustri:  nullKePtr(k.MentorIndustri),
	}
}

const selectKelompok = `SELECT k.kode_kelompok, k.nama, k.kode_proyek, k.nama_proyek, k.mitra_perusahaan, k.mentor_industri,
	k.pembimbing_kode_dosen, d.nama, k.mitra_user_id::text, m.nama
	FROM kelompok k
	JOIN users d ON d.kode_dosen = k.pembimbing_kode_dosen
	LEFT JOIN users m ON m.id = k.mitra_user_id `

type pemindai interface{ Scan(dest ...any) error }

func scanKelompok(s pemindai) (KelompokRow, error) {
	var k KelompokRow
	err := s.Scan(&k.Kode, &k.Nama, &k.KodeProyek, &k.NamaProyek, &k.MitraPerusahaan, &k.MentorIndustri,
		&k.PembimbingKode, &k.PembimbingNama, &k.MitraUserID, &k.MitraNama)
	return k, err
}

func AmbilKelompok(ctx context.Context, q DBTX, kode string) (KelompokRow, error) {
	return scanKelompok(q.QueryRowContext(ctx, selectKelompok+`WHERE k.kode_kelompok = $1`, kode))
}

type FilterKelompok struct {
	Principal model.Principal
	Cari      string
	Limit     int
	Offset    int
}

var pelolosLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// DaftarKelompok mengembalikan kelompok yang boleh dilihat principal beserta total.
func DaftarKelompok(ctx context.Context, q DBTX, f FilterKelompok) ([]KelompokRow, int, error) {
	where := []string{"TRUE"}
	var args []any
	tambah := func(kondisi string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(kondisi, "$?", fmt.Sprintf("$%d", len(args))))
	}
	switch f.Principal.Peran {
	case model.PeranKoordinator:
	case model.PeranMahasiswa:
		tambah("k.kode_kelompok IN (SELECT kode_kelompok FROM anggota_kelompok WHERE nrp = $?)", f.Principal.NRP)
	case model.PeranDosen:
		tambah("k.pembimbing_kode_dosen = $?", f.Principal.KodeDosen)
	case model.PeranMitra:
		tambah("k.mitra_user_id = $?", f.Principal.UserID)
	default:
		where = append(where, "FALSE")
	}
	if f.Cari != "" {
		tambah("(k.kode_kelompok ILIKE $? OR k.nama ILIKE $?)", "%"+pelolosLike.Replace(f.Cari)+"%")
	}
	kondisi := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM kelompok k`+kondisi, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	rows, err := q.QueryContext(ctx,
		selectKelompok+kondisi+fmt.Sprintf(" ORDER BY k.kode_kelompok LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hasil := []KelompokRow{}
	for rows.Next() {
		k, err := scanKelompok(rows)
		if err != nil {
			return nil, 0, err
		}
		hasil = append(hasil, k)
	}
	return hasil, total, rows.Err()
}

// DaftarAnggota mengembalikan anggota per kode kelompok.
func DaftarAnggota(ctx context.Context, q DBTX, kode []string) (map[string][]model.Anggota, error) {
	hasil := map[string][]model.Anggota{}
	if len(kode) == 0 {
		return hasil, nil
	}
	rows, err := q.QueryContext(ctx,
		`SELECT kode_kelompok, nrp, nama FROM anggota_kelompok WHERE kode_kelompok = ANY($1) ORDER BY kode_kelompok, nrp`, kode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var a model.Anggota
		if err := rows.Scan(&k, &a.NRP, &a.Nama); err != nil {
			return nil, err
		}
		hasil[k] = append(hasil[k], a)
	}
	return hasil, rows.Err()
}

func NRPAnggota(ctx context.Context, q DBTX, kode string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT nrp FROM anggota_kelompok WHERE kode_kelompok = $1 ORDER BY nrp`, kode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hasil := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		hasil = append(hasil, n)
	}
	return hasil, rows.Err()
}

func AdalahAnggota(ctx context.Context, q DBTX, kode, nrp string) (bool, error) {
	var ada bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM anggota_kelompok WHERE kode_kelompok = $1 AND nrp = $2)`, kode, nrp).Scan(&ada)
	return ada, err
}

func KelompokAda(ctx context.Context, q DBTX, kode string) (bool, error) {
	var ada bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM kelompok WHERE kode_kelompok = $1)`, kode).Scan(&ada)
	return ada, err
}

// KelompokDariNRP mengembalikan kode kelompok mahasiswa, atau "" bila belum tergabung.
func KelompokDariNRP(ctx context.Context, q DBTX, nrp string) (string, error) {
	var kode string
	err := q.QueryRowContext(ctx, `SELECT kode_kelompok FROM anggota_kelompok WHERE nrp = $1`, nrp).Scan(&kode)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return kode, err
}

type KelompokBaru struct {
	Kode            string
	Nama            string
	KodeProyek      string
	NamaProyek      string
	MitraPerusahaan *string
	MentorIndustri  *string
	PembimbingKode  string
	MitraUserID     *string
}

func SimpanKelompok(ctx context.Context, q DBTX, k KelompokBaru) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO kelompok (kode_kelompok, nama, kode_proyek, nama_proyek, mitra_perusahaan, mentor_industri,
			pembimbing_kode_dosen, mitra_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (kode_kelompok) DO UPDATE SET
			nama = EXCLUDED.nama,
			kode_proyek = EXCLUDED.kode_proyek,
			nama_proyek = EXCLUDED.nama_proyek,
			mitra_perusahaan = EXCLUDED.mitra_perusahaan,
			mentor_industri = EXCLUDED.mentor_industri,
			pembimbing_kode_dosen = EXCLUDED.pembimbing_kode_dosen,
			mitra_user_id = EXCLUDED.mitra_user_id`,
		k.Kode, k.Nama, k.KodeProyek, k.NamaProyek, k.MitraPerusahaan, k.MentorIndustri, k.PembimbingKode, k.MitraUserID)
	return err
}

func TambahAnggota(ctx context.Context, q DBTX, kode, nrp, nama string) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO anggota_kelompok (kode_kelompok, nrp, nama) VALUES ($1, $2, $3)
		 ON CONFLICT (kode_kelompok, nrp) DO UPDATE SET nama = EXCLUDED.nama`, kode, nrp, nama)
	return err
}

// KunciKelompok mengunci baris kelompok agar pencatatan nomor sprint review berurutan.
func KunciKelompok(ctx context.Context, q DBTX, kode string) error {
	var x string
	return q.QueryRowContext(ctx, `SELECT kode_kelompok FROM kelompok WHERE kode_kelompok = $1 FOR UPDATE`, kode).Scan(&x)
}
