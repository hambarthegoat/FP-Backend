package repository

import (
	"context"
	"database/sql"

	"github.com/hambarthegoat/FP-Backend/internal/model"
)

// ---- tindak lanjut (M4-04) ----

// TLRow adalah tindak lanjut beserta konteks review asalnya (kelompok dan nomor sprint review).
type TLRow struct {
	model.TindakLanjut
	BeritaAcaraID string
	KodeKelompok  string
	NomorAsal     int
}

func TambahTindakLanjut(ctx context.Context, q DBTX, baID, deskripsi, pjNRP, tenggat string) (string, error) {
	var id string
	err := q.QueryRowContext(ctx,
		`INSERT INTO tindak_lanjut (berita_acara_id, deskripsi, penanggung_jawab_nrp, tenggat)
		 VALUES ($1, $2, $3, $4::date) RETURNING id::text`,
		baID, deskripsi, pjNRP, tenggat).Scan(&id)
	return id, err
}

// AmbilTindakLanjut membaca satu tindak lanjut; kunci=true memakai SELECT ... FOR UPDATE.
func AmbilTindakLanjut(ctx context.Context, q DBTX, id, hariIni string, kunci bool) (TLRow, error) {
	query := `SELECT tl.id::text, tl.deskripsi, tl.penanggung_jawab_nrp, to_char(tl.tenggat, 'YYYY-MM-DD'),
		tl.status, tl.catatan_status, tl.ditinjau_pada_review_id::text,
		(tl.status = 'terbuka' AND tl.tenggat < $2::date),
		tl.berita_acara_id::text, sr.kode_kelompok, sr.nomor
		FROM tindak_lanjut tl
		JOIN berita_acara ba ON ba.id = tl.berita_acara_id
		JOIN sprint_review sr ON sr.id = ba.sprint_review_id
		WHERE tl.id = $1`
	if kunci {
		query += ` FOR UPDATE OF tl`
	}
	var t TLRow
	var catatan, ditinjau sql.NullString
	err := q.QueryRowContext(ctx, query, id, hariIni).Scan(
		&t.ID, &t.Deskripsi, &t.PenanggungJawabNRP, &t.Tenggat,
		&t.Status, &catatan, &ditinjau, &t.Terlambat,
		&t.BeritaAcaraID, &t.KodeKelompok, &t.NomorAsal)
	t.CatatanStatus, t.DitinjauPadaReviewID = nullKePtr(catatan), nullKePtr(ditinjau)
	return t, err
}

func PerbaruiTindakLanjut(ctx context.Context, q DBTX, id, status string, catatan, ditinjauPadaReviewID *string) error {
	_, err := q.ExecContext(ctx,
		`UPDATE tindak_lanjut SET status = $2, catatan_status = $3, ditinjau_pada_review_id = $4::uuid, updated_at = now()
		 WHERE id = $1`,
		id, status, catatan, ditinjauPadaReviewID)
	return err
}

// AmbilKelompokNomorSR mengembalikan kelompok dan nomor sebuah sprint review.
func AmbilKelompokNomorSR(ctx context.Context, q DBTX, srID string) (kode string, nomor int, err error) {
	err = q.QueryRowContext(ctx, `SELECT kode_kelompok, nomor FROM sprint_review WHERE id = $1`, srID).Scan(&kode, &nomor)
	return kode, nomor, err
}
