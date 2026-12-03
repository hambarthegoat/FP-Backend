package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/model"
)

// ---- sprint review ----

func NomorTerakhir(ctx context.Context, q DBTX, kode string) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COALESCE(MAX(nomor), 0) FROM sprint_review WHERE kode_kelompok = $1`, kode).Scan(&n)
	return n, err
}

func TambahSprintReview(ctx context.Context, q DBTX, kode string, nomor int, mulai, selesai time.Time, tempat, oleh string) (string, error) {
	var id string
	err := q.QueryRowContext(ctx,
		`INSERT INTO sprint_review (kode_kelompok, nomor, mulai, selesai, tempat_atau_tautan, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`,
		kode, nomor, mulai, selesai, tempat, oleh).Scan(&id)
	return id, err
}

func DaftarSprintReview(ctx context.Context, q DBTX, kode string) ([]model.SprintReview, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT sr.id::text, sr.kode_kelompok, sr.nomor, sr.mulai, sr.selesai, sr.tempat_atau_tautan, ba.id::text, ba.status
		 FROM sprint_review sr JOIN berita_acara ba ON ba.sprint_review_id = sr.id
		 WHERE sr.kode_kelompok = $1 ORDER BY sr.nomor`, kode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hasil := []model.SprintReview{}
	for rows.Next() {
		var s model.SprintReview
		if err := rows.Scan(&s.ID, &s.KodeKelompok, &s.Nomor, &s.Mulai, &s.Selesai, &s.TempatAtauTautan, &s.BeritaAcaraID, &s.StatusBeritaAcara); err != nil {
			return nil, err
		}
		hasil = append(hasil, s)
	}
	return hasil, rows.Err()
}

// ---- berita acara ----

type BARow struct {
	ID                      string
	SprintReviewID          string
	KodeKelompok            string
	Nomor                   int
	Mulai                   time.Time
	Selesai                 time.Time
	Status                  string
	Versi                   int
	DraftVersion            int
	Agenda                  string
	RingkasanCapaian        string
	Kendala                 string
	DemoYangDiperlihatkan   string
	TautanBukti             string
	UmpanBalikPembimbing    string
	UmpanBalikMitra         string
	Keputusan               string
	RencanaSprintBerikutnya string
	NotulisNRP              sql.NullString
	DisetujuiOleh           sql.NullString
	DisetujuiPada           sql.NullTime
	UpdatedAt               time.Time
}

func (b BARow) Isi(kehadiran []model.Kehadiran, progres []model.ProgresAnggota) model.IsiBeritaAcara {
	return model.IsiBeritaAcara{
		Agenda:                  b.Agenda,
		RingkasanCapaian:        b.RingkasanCapaian,
		Kendala:                 b.Kendala,
		DemoYangDiperlihatkan:   b.DemoYangDiperlihatkan,
		TautanBukti:             b.TautanBukti,
		Keputusan:               b.Keputusan,
		RencanaSprintBerikutnya: b.RencanaSprintBerikutnya,
		NotulisNRP:              nullKePtr(b.NotulisNRP),
		ProgresAnggota:          progres,
		Kehadiran:               kehadiran,
	}
}

func (b BARow) SprintReviewRingkas() model.SprintReviewRingkas {
	return model.SprintReviewRingkas{ID: b.SprintReviewID, KodeKelompok: b.KodeKelompok, Nomor: b.Nomor, Mulai: b.Mulai, Selesai: b.Selesai}
}

func TambahBeritaAcara(ctx context.Context, q DBTX, sprintReviewID string) (string, error) {
	var id string
	err := q.QueryRowContext(ctx,
		`INSERT INTO berita_acara (sprint_review_id) VALUES ($1) RETURNING id::text`, sprintReviewID).Scan(&id)
	return id, err
}

// AmbilBeritaAcara membaca satu berita acara; kunci=true memakai SELECT ... FOR UPDATE.
func AmbilBeritaAcara(ctx context.Context, q DBTX, id string, kunci bool) (BARow, error) {
	query := `SELECT ba.id::text, sr.id::text, sr.kode_kelompok, sr.nomor, sr.mulai, sr.selesai,
		ba.status, ba.versi, ba.draft_version,
		ba.agenda, ba.ringkasan_capaian, ba.kendala, ba.demo_yang_diperlihatkan, ba.tautan_bukti,
		ba.umpan_balik_pembimbing, ba.umpan_balik_mitra, ba.keputusan, ba.rencana_sprint_berikutnya,
		ba.notulis_nrp, ba.disetujui_oleh::text, ba.disetujui_pada, ba.updated_at
		FROM berita_acara ba JOIN sprint_review sr ON sr.id = ba.sprint_review_id
		WHERE ba.id = $1`
	if kunci {
		query += ` FOR UPDATE OF ba`
	}
	var b BARow
	err := q.QueryRowContext(ctx, query, id).Scan(
		&b.ID, &b.SprintReviewID, &b.KodeKelompok, &b.Nomor, &b.Mulai, &b.Selesai,
		&b.Status, &b.Versi, &b.DraftVersion,
		&b.Agenda, &b.RingkasanCapaian, &b.Kendala, &b.DemoYangDiperlihatkan, &b.TautanBukti,
		&b.UmpanBalikPembimbing, &b.UmpanBalikMitra, &b.Keputusan, &b.RencanaSprintBerikutnya,
		&b.NotulisNRP, &b.DisetujuiOleh, &b.DisetujuiPada, &b.UpdatedAt)
	return b, err
}

func DaftarKehadiran(ctx context.Context, q DBTX, baID string) ([]model.Kehadiran, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT tipe_peserta, peserta_identitas, nama_peserta, mewakili, hadir, keterangan
		 FROM kehadiran WHERE berita_acara_id = $1
		 ORDER BY array_position(ARRAY['anggota','pembimbing','mitra','asdos','tamu'], tipe_peserta), peserta_identitas, nama_peserta`, baID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hasil := []model.Kehadiran{}
	for rows.Next() {
		var k model.Kehadiran
		var identitas, mewakili, ket sql.NullString
		if err := rows.Scan(&k.TipePeserta, &identitas, &k.NamaPeserta, &mewakili, &k.Hadir, &ket); err != nil {
			return nil, err
		}
		k.PesertaIdentitas, k.Mewakili, k.Keterangan = nullKePtr(identitas), nullKePtr(mewakili), nullKePtr(ket)
		hasil = append(hasil, k)
	}
	return hasil, rows.Err()
}

// DaftarProgres mengembalikan progres untuk setiap anggota kelompok (kosong bila belum diisi).
func DaftarProgres(ctx context.Context, q DBTX, baID, kode string) ([]model.ProgresAnggota, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT a.nrp, a.nama, COALESCE(p.task_selesai, ''), COALESCE(p.task_rencana, '')
		 FROM anggota_kelompok a
		 LEFT JOIN progres_anggota p ON p.nrp = a.nrp AND p.berita_acara_id = $1
		 WHERE a.kode_kelompok = $2 ORDER BY a.nrp`, baID, kode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hasil := []model.ProgresAnggota{}
	for rows.Next() {
		var p model.ProgresAnggota
		if err := rows.Scan(&p.NRP, &p.Nama, &p.TaskSelesai, &p.TaskRencana); err != nil {
			return nil, err
		}
		hasil = append(hasil, p)
	}
	return hasil, rows.Err()
}

const selectTindakLanjut = `SELECT tl.id::text, tl.deskripsi, tl.penanggung_jawab_nrp, to_char(tl.tenggat, 'YYYY-MM-DD'),
	tl.status, tl.catatan_status, tl.ditinjau_pada_review_id::text,
	(tl.status = 'terbuka' AND tl.tenggat < $1::date)
	FROM tindak_lanjut tl `

func scanTindakLanjut(rows *sql.Rows) ([]model.TindakLanjut, error) {
	defer rows.Close()
	hasil := []model.TindakLanjut{}
	for rows.Next() {
		var t model.TindakLanjut
		var catatan, ditinjau sql.NullString
		if err := rows.Scan(&t.ID, &t.Deskripsi, &t.PenanggungJawabNRP, &t.Tenggat, &t.Status, &catatan, &ditinjau, &t.Terlambat); err != nil {
			return nil, err
		}
		t.CatatanStatus, t.DitinjauPadaReviewID = nullKePtr(catatan), nullKePtr(ditinjau)
		hasil = append(hasil, t)
	}
	return hasil, rows.Err()
}

// DaftarTindakLanjutBA mengembalikan tindak lanjut yang dibuat pada berita acara ini.
func DaftarTindakLanjutBA(ctx context.Context, q DBTX, baID, hariIni string) ([]model.TindakLanjut, error) {
	rows, err := q.QueryContext(ctx, selectTindakLanjut+`WHERE tl.berita_acara_id = $2 ORDER BY tl.tenggat, tl.deskripsi`, hariIni, baID)
	if err != nil {
		return nil, err
	}
	return scanTindakLanjut(rows)
}

// DaftarTindakLanjutPerluDitinjau mengembalikan tindak lanjut terbuka dari review nomor nomorSebelumnya
// yang belum ditinjau pada sprint review srIni.
func DaftarTindakLanjutPerluDitinjau(ctx context.Context, q DBTX, kode string, nomorSebelumnya int, srIni, hariIni string) ([]model.TindakLanjut, error) {
	rows, err := q.QueryContext(ctx, selectTindakLanjut+`
		JOIN berita_acara ba ON ba.id = tl.berita_acara_id
		JOIN sprint_review sr ON sr.id = ba.sprint_review_id
		WHERE sr.kode_kelompok = $2 AND sr.nomor = $3 AND tl.status = 'terbuka'
		  AND (tl.ditinjau_pada_review_id IS NULL OR tl.ditinjau_pada_review_id <> $4)
		ORDER BY tl.tenggat, tl.deskripsi`, hariIni, kode, nomorSebelumnya, srIni)
	if err != nil {
		return nil, err
	}
	return scanTindakLanjut(rows)
}

type IsiDraf struct {
	Agenda                  string
	RingkasanCapaian        string
	Kendala                 string
	DemoYangDiperlihatkan   string
	TautanBukti             string
	Keputusan               string
	RencanaSprintBerikutnya string
	NotulisNRP              *string
}

// PerbaruiDraf menerapkan kunci optimistis: hanya berhasil bila status masih draf dan
// draft_version sama dengan yang dibawa klien. ok=false berarti 0 baris berubah.
func PerbaruiDraf(ctx context.Context, q DBTX, id string, versiDraf int, isi IsiDraf) (versiBaru int, ok bool, err error) {
	err = q.QueryRowContext(ctx,
		`UPDATE berita_acara SET
			agenda = $3, ringkasan_capaian = $4, kendala = $5, demo_yang_diperlihatkan = $6,
			tautan_bukti = $7, keputusan = $8, rencana_sprint_berikutnya = $9, notulis_nrp = $10,
			draft_version = draft_version + 1, updated_at = now()
		 WHERE id = $1 AND status = 'draf' AND draft_version = $2
		 RETURNING draft_version`,
		id, versiDraf, isi.Agenda, isi.RingkasanCapaian, isi.Kendala, isi.DemoYangDiperlihatkan,
		isi.TautanBukti, isi.Keputusan, isi.RencanaSprintBerikutnya, isi.NotulisNRP).Scan(&versiBaru)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return versiBaru, true, nil
}

func GantiKehadiran(ctx context.Context, q DBTX, baID string, daftar []model.Kehadiran) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM kehadiran WHERE berita_acara_id = $1`, baID); err != nil {
		return err
	}
	for _, k := range daftar {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO kehadiran (berita_acara_id, tipe_peserta, peserta_identitas, nama_peserta, mewakili, hadir, keterangan)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			baID, k.TipePeserta, k.PesertaIdentitas, k.NamaPeserta, k.Mewakili, k.Hadir, k.Keterangan); err != nil {
			return err
		}
	}
	return nil
}

func SimpanProgres(ctx context.Context, q DBTX, baID string, daftar []model.ProgresAnggota) error {
	for _, p := range daftar {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO progres_anggota (berita_acara_id, nrp, task_selesai, task_rencana) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (berita_acara_id, nrp) DO UPDATE SET
				task_selesai = EXCLUDED.task_selesai, task_rencana = EXCLUDED.task_rencana`,
			baID, p.NRP, p.TaskSelesai, p.TaskRencana); err != nil {
			return err
		}
	}
	return nil
}

func UbahStatus(ctx context.Context, q DBTX, id, status string) error {
	_, err := q.ExecContext(ctx, `UPDATE berita_acara SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	return err
}

func TambahVersi(ctx context.Context, q DBTX, baID string, versi int, snapshot []byte, oleh string, pada time.Time) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO versi_berita_acara (berita_acara_id, versi, snapshot_json, diajukan_oleh, diajukan_pada)
		 VALUES ($1, $2, $3::jsonb, $4, $5)`,
		baID, versi, string(snapshot), oleh, pada)
	return err
}

func TambahRiwayat(ctx context.Context, q DBTX, baID, oleh string, dari *string, ke string, alasan *string) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO riwayat_berita_acara (berita_acara_id, oleh_user_id, dari_status, ke_status, alasan)
		 VALUES ($1, $2, $3, $4, $5)`,
		baID, oleh, dari, ke, alasan)
	return err
}
