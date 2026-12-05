package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
)

// ---- sprint review (M4-02) ----

// CatatSprintReview mencatat sprint review baru dan membuat berita acara draf-nya
// dalam satu transaksi. Baris kelompok dikunci agar nomor berurutan tanpa celah.
func (s *Service) CatatSprintReview(ctx context.Context, p model.Principal, kode string, in InputSprintReview) (model.SprintReview, error) {
	k, err := s.ambilKelompok(ctx, s.db, kode)
	if err != nil {
		return model.SprintReview{}, err
	}
	switch p.Peran {
	case model.PeranKoordinator:
	case model.PeranMahasiswa:
		if err := s.bolehBacaKelompok(ctx, s.db, p, k); err != nil {
			return model.SprintReview{}, err
		}
	default:
		return model.SprintReview{}, apperr.Dilarang()
	}
	if f := ValidasiSprintReview(in); f.Ada() {
		return model.SprintReview{}, apperr.Validasi("", f)
	}

	var hasil model.SprintReview
	err = repository.DalamTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := repository.KunciKelompok(ctx, tx, kode); err != nil {
			return err
		}
		terakhir, err := repository.NomorTerakhir(ctx, tx, kode)
		if err != nil {
			return err
		}
		if err := CekNomorBaru(terakhir, *in.Nomor); err != nil {
			return err
		}
		tempat := strings.TrimSpace(in.TempatAtauTautan)
		srID, err := repository.TambahSprintReview(ctx, tx, kode, *in.Nomor, *in.Mulai, *in.Selesai, tempat, p.UserID)
		if err != nil {
			return err
		}
		baID, err := repository.TambahBeritaAcara(ctx, tx, srID)
		if err != nil {
			return err
		}
		if err := repository.TambahRiwayat(ctx, tx, baID, p.UserID, nil, model.StatusDraf, nil); err != nil {
			return err
		}
		hasil = model.SprintReview{
			ID: srID, KodeKelompok: kode, Nomor: *in.Nomor, Mulai: *in.Mulai, Selesai: *in.Selesai,
			TempatAtauTautan: tempat, BeritaAcaraID: baID, StatusBeritaAcara: model.StatusDraf,
		}
		return nil
	})
	if _, unik := repository.PelanggaranUnik(err); unik {
		return model.SprintReview{}, apperr.Konflik("REVIEW_SUDAH_ADA", fmt.Sprintf("Sprint review nomor %d sudah tercatat", *in.Nomor), nil)
	}
	return hasil, err
}

func (s *Service) DaftarSprintReview(ctx context.Context, p model.Principal, kode string) ([]model.SprintReview, error) {
	k, err := s.ambilKelompok(ctx, s.db, kode)
	if err != nil {
		return nil, err
	}
	if err := s.bolehBacaKelompok(ctx, s.db, p, k); err != nil {
		return nil, err
	}
	return repository.DaftarSprintReview(ctx, s.db, kode)
}

// ---- berita acara (M4-03, M4-05) ----

// muatBA membaca berita acara beserta kelompoknya dan memeriksa hak baca pemanggil.
func (s *Service) muatBA(ctx context.Context, p model.Principal, id string) (repository.BARow, repository.KelompokRow, error) {
	ba, err := repository.AmbilBeritaAcara(ctx, s.db, id, false)
	if errors.Is(err, sql.ErrNoRows) {
		return ba, repository.KelompokRow{}, apperr.TidakDitemukan()
	}
	if err != nil {
		return ba, repository.KelompokRow{}, err
	}
	k, err := s.ambilKelompok(ctx, s.db, ba.KodeKelompok)
	if err != nil {
		return ba, k, err
	}
	return ba, k, s.bolehBacaKelompok(ctx, s.db, p, k)
}

func (s *Service) DetailBeritaAcara(ctx context.Context, p model.Principal, id string) (model.BeritaAcara, error) {
	ba, k, err := s.muatBA(ctx, p, id)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	return s.rakitBA(ctx, s.db, ba, k)
}

func (s *Service) rakitBA(ctx context.Context, q repository.DBTX, ba repository.BARow, k repository.KelompokRow) (model.BeritaAcara, error) {
	kehadiran, err := repository.DaftarKehadiran(ctx, q, ba.ID)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	progres, err := repository.DaftarProgres(ctx, q, ba.ID, ba.KodeKelompok)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	hari := s.hariIni()
	tl, err := repository.DaftarTindakLanjutBA(ctx, q, ba.ID, hari)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	perlu := []model.TindakLanjut{}
	if ba.Nomor > 1 {
		if perlu, err = repository.DaftarTindakLanjutPerluDitinjau(ctx, q, ba.KodeKelompok, ba.Nomor-1, ba.SprintReviewID, hari); err != nil {
			return model.BeritaAcara{}, err
		}
	}
	out := model.BeritaAcara{
		IsiBeritaAcara:            ba.Isi(kehadiran, progres),
		ID:                        ba.ID,
		SprintReview:              ba.SprintReviewRingkas(),
		Identitas:                 k.Identitas(),
		Status:                    ba.Status,
		Versi:                     ba.Versi,
		DraftVersion:              ba.DraftVersion,
		UmpanBalikPembimbing:      ba.UmpanBalikPembimbing,
		UmpanBalikMitra:           ba.UmpanBalikMitra,
		DisetujuiOleh:             nullStr(ba.DisetujuiOleh),
		TindakLanjut:              tl,
		TindakLanjutPerluDitinjau: perlu,
		DiperbaruiPada:            ba.UpdatedAt,
	}
	if ba.DisetujuiPada.Valid {
		t := ba.DisetujuiPada.Time
		out.DisetujuiPada = &t
	}
	return out, nil
}

// InputDraf: field bernilai nil tidak diubah. Daftar kehadiran yang dikirim menggantikan
// seluruh daftar lama; progres_anggota di-upsert per nrp.
type InputDraf struct {
	DraftVersion            *int                    `json:"draft_version"`
	Agenda                  *string                 `json:"agenda"`
	RingkasanCapaian        *string                 `json:"ringkasan_capaian"`
	Kendala                 *string                 `json:"kendala"`
	DemoYangDiperlihatkan   *string                 `json:"demo_yang_diperlihatkan"`
	TautanBukti             *string                 `json:"tautan_bukti"`
	Keputusan               *string                 `json:"keputusan"`
	RencanaSprintBerikutnya *string                 `json:"rencana_sprint_berikutnya"`
	NotulisNRP              *string                 `json:"notulis_nrp"`
	ProgresAnggota          *[]model.ProgresAnggota `json:"progres_anggota"`
	Kehadiran               *[]model.Kehadiran      `json:"kehadiran"`
}

func pilih(baru *string, lama string) string {
	if baru != nil {
		return *baru
	}
	return lama
}

// SimpanDraf menerapkan kunci optimistis lewat draft_version (proposal E4, AC-6).
func (s *Service) SimpanDraf(ctx context.Context, p model.Principal, id string, in InputDraf) (model.BeritaAcara, error) {
	ba, k, err := s.muatBA(ctx, p, id)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	if p.Peran != model.PeranMahasiswa {
		return model.BeritaAcara{}, apperr.Dilarang()
	}
	if in.DraftVersion == nil {
		return model.BeritaAcara{}, apperr.ValidasiField("draft_version", "wajib diisi")
	}
	if ba.Status != model.StatusDraf {
		return model.BeritaAcara{}, galatTerkunci()
	}

	isi := repository.IsiDraf{
		Agenda:                  pilih(in.Agenda, ba.Agenda),
		RingkasanCapaian:        pilih(in.RingkasanCapaian, ba.RingkasanCapaian),
		Kendala:                 pilih(in.Kendala, ba.Kendala),
		DemoYangDiperlihatkan:   pilih(in.DemoYangDiperlihatkan, ba.DemoYangDiperlihatkan),
		TautanBukti:             pilih(in.TautanBukti, ba.TautanBukti),
		Keputusan:               pilih(in.Keputusan, ba.Keputusan),
		RencanaSprintBerikutnya: pilih(in.RencanaSprintBerikutnya, ba.RencanaSprintBerikutnya),
		NotulisNRP:              nullStr(ba.NotulisNRP),
	}
	if in.NotulisNRP != nil {
		isi.NotulisNRP = kosongJadiNil(strings.TrimSpace(*in.NotulisNRP))
	}
	cek := model.IsiBeritaAcara{
		Agenda: isi.Agenda, RingkasanCapaian: isi.RingkasanCapaian, Kendala: isi.Kendala,
		DemoYangDiperlihatkan: isi.DemoYangDiperlihatkan, TautanBukti: isi.TautanBukti,
		Keputusan: isi.Keputusan, RencanaSprintBerikutnya: isi.RencanaSprintBerikutnya, NotulisNRP: isi.NotulisNRP,
	}
	var kehadiran []model.Kehadiran
	if in.Kehadiran != nil {
		kehadiran = NormalisasiKehadiran(*in.Kehadiran)
		cek.Kehadiran = kehadiran
	}
	if in.ProgresAnggota != nil {
		cek.ProgresAnggota = *in.ProgresAnggota
	}
	anggota, err := repository.NRPAnggota(ctx, s.db, k.Kode)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	if f := ValidasiDraf(cek, anggota); f.Ada() {
		return model.BeritaAcara{}, apperr.Validasi("", f)
	}

	err = repository.DalamTx(ctx, s.db, func(tx *sql.Tx) error {
		_, ok, err := repository.PerbaruiDraf(ctx, tx, id, *in.DraftVersion, isi)
		if err != nil {
			return err
		}
		if !ok {
			kini, err := repository.AmbilBeritaAcara(ctx, tx, id, false)
			if err != nil {
				return err
			}
			if kini.Status != model.StatusDraf {
				return galatTerkunci()
			}
			return apperr.Konflik("DRAF_BERUBAH", "Draf sudah diubah anggota lain",
				map[string]int{"draft_version_terbaru": kini.DraftVersion})
		}
		if in.Kehadiran != nil {
			if err := repository.GantiKehadiran(ctx, tx, id, kehadiran); err != nil {
				return err
			}
		}
		if in.ProgresAnggota != nil {
			if err := repository.SimpanProgres(ctx, tx, id, *in.ProgresAnggota); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.BeritaAcara{}, err
	}
	return s.DetailBeritaAcara(ctx, p, id)
}

func galatTerkunci() error {
	return apperr.Konflik("BA_TERKUNCI", "Berita acara sudah diajukan dan tidak dapat diubah", nil)
}

// Ajukan menjalankan pengajuan berita acara sebagai satu transaksi (proposal E4):
// kunci baris → cek status → validasi → cek tindak lanjut → ubah status → arsip versi → riwayat.
func (s *Service) Ajukan(ctx context.Context, p model.Principal, id string) (model.BeritaAcara, error) {
	_, k, err := s.muatBA(ctx, p, id)
	if err != nil {
		return model.BeritaAcara{}, err
	}
	if p.Peran != model.PeranMahasiswa {
		return model.BeritaAcara{}, apperr.Dilarang()
	}

	err = repository.DalamTx(ctx, s.db, func(tx *sql.Tx) error {
		ba, err := repository.AmbilBeritaAcara(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if ba.Status != model.StatusDraf {
			return apperr.Konflik("TRANSISI_TIDAK_SAH",
				fmt.Sprintf("Berita acara berstatus %s tidak dapat diajukan", ba.Status), nil)
		}
		kehadiran, err := repository.DaftarKehadiran(ctx, tx, id)
		if err != nil {
			return err
		}
		progres, err := repository.DaftarProgres(ctx, tx, id, ba.KodeKelompok)
		if err != nil {
			return err
		}
		anggota, err := repository.NRPAnggota(ctx, tx, ba.KodeKelompok)
		if err != nil {
			return err
		}
		isi := ba.Isi(kehadiran, progres)
		sekarang := s.clock.Now()
		if err := ValidasiPengajuan(sekarang, ba.Mulai, isi, anggota); err != nil {
			return err
		}

		hari := s.hariIni()
		if ba.Nomor > 1 {
			belum, err := repository.DaftarTindakLanjutPerluDitinjau(ctx, tx, ba.KodeKelompok, ba.Nomor-1, ba.SprintReviewID, hari)
			if err != nil {
				return err
			}
			if len(belum) > 0 {
				ids := make([]string, len(belum))
				for i, t := range belum {
					ids[i] = t.ID
				}
				return apperr.Konflik("TINDAK_LANJUT_BELUM_DITINJAU",
					"Masih ada tindak lanjut review sebelumnya yang belum ditinjau",
					map[string][]string{"tindak_lanjut_id": ids})
			}
		}
		tl, err := repository.DaftarTindakLanjutBA(ctx, tx, id, hari)
		if err != nil {
			return err
		}
		snapshot, err := json.Marshal(model.SnapshotVersi{
			IsiBeritaAcara: isi,
			SprintReview:   ba.SprintReviewRingkas(),
			Identitas:      k.Identitas(),
			TindakLanjut:   tl,
		})
		if err != nil {
			return err
		}

		if err := repository.UbahStatus(ctx, tx, id, model.StatusDiajukan); err != nil {
			return err
		}
		if err := repository.TambahVersi(ctx, tx, id, ba.Versi, snapshot, p.UserID, sekarang); err != nil {
			return err
		}
		return repository.TambahRiwayat(ctx, tx, id, p.UserID, strPtr(model.StatusDraf), model.StatusDiajukan, nil)
	})
	if err != nil {
		return model.BeritaAcara{}, err
	}
	return s.DetailBeritaAcara(ctx, p, id)
}
