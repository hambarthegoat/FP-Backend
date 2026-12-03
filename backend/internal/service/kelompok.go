package service

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/repository"
)

// DomainEmailMahasiswa dipakai untuk membuat email login mahasiswa hasil impor: {nrp}@domain.
const DomainEmailMahasiswa = "student.contoh.ac.id"

var (
	kolomWajibKelompok = []string{"kode_kelompok", "nama", "pembimbing", "kode_proyek", "nama_proyek"}
	kolomWajibAnggota  = []string{"kode_kelompok", "nrp", "nama"}
)

func (s *Service) DaftarKelompok(ctx context.Context, p model.Principal, cari string, halaman, perHalaman int) (model.HalamanKelompok, error) {
	rows, total, err := repository.DaftarKelompok(ctx, s.db, repository.FilterKelompok{
		Principal: p,
		Cari:      strings.TrimSpace(cari),
		Limit:     perHalaman,
		Offset:    (halaman - 1) * perHalaman,
	})
	if err != nil {
		return model.HalamanKelompok{}, err
	}
	kode := make([]string, len(rows))
	for i, r := range rows {
		kode[i] = r.Kode
	}
	anggota, err := repository.DaftarAnggota(ctx, s.db, kode)
	if err != nil {
		return model.HalamanKelompok{}, err
	}
	data := make([]model.Kelompok, len(rows))
	for i, r := range rows {
		data[i] = r.KeModel(anggota[r.Kode])
	}
	return model.HalamanKelompok{Data: data, Halaman: halaman, PerHalaman: perHalaman, Total: total}, nil
}

type barisCSV struct {
	nomor int
	nilai map[string]string
}

// bacaCSV membaca seluruh berkas, memastikan kolom wajib ada, dan mengembalikan baris data.
func bacaCSV(r io.Reader, berkas string, wajib []string) ([]barisCSV, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	semua, err := cr.ReadAll()
	if err != nil {
		return nil, galatCSV("Berkas CSV tidak dapat dibaca", berkas, err.Error())
	}
	if len(semua) == 0 {
		return nil, galatCSV("Berkas CSV kosong", berkas, "berkas kosong")
	}
	idx := map[string]int{}
	for i, h := range semua[0] {
		h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, string(rune(0xFEFF)))))
		idx[h] = i
	}
	var f apperr.Fields
	for _, k := range wajib {
		if _, ok := idx[k]; !ok {
			f.Tambah(berkas, "kolom "+k+" tidak ada")
		}
	}
	if f.Ada() {
		return nil, apperr.Baru(http.StatusUnprocessableEntity, "FORMAT_CSV_SALAH", "Kolom wajib tidak ditemukan", []apperr.DetailField(f))
	}
	var hasil []barisCSV
	for i, rec := range semua[1:] {
		kosong := true
		nilai := map[string]string{}
		for kolom, j := range idx {
			if j < len(rec) {
				v := strings.TrimSpace(rec[j])
				nilai[kolom] = v
				if v != "" {
					kosong = false
				}
			}
		}
		if kosong {
			continue
		}
		hasil = append(hasil, barisCSV{nomor: i + 2, nilai: nilai})
	}
	return hasil, nil
}

func galatCSV(pesan, berkas, detail string) error {
	return apperr.Baru(http.StatusUnprocessableEntity, "FORMAT_CSV_SALAH", pesan,
		[]apperr.DetailField{{Field: berkas, Pesan: detail}})
}

// Impor memproses berkas kelompok lalu berkas anggota. Masing-masing berkas berjalan dalam
// satu transaksi; tiap baris dilindungi SAVEPOINT sehingga baris gagal dilaporkan tanpa
// membatalkan baris lain.
func (s *Service) Impor(ctx context.Context, berkasKelompok, berkasAnggota io.Reader) (model.HasilImpor, error) {
	barisK, err := bacaCSV(berkasKelompok, "berkas_kelompok", kolomWajibKelompok)
	if err != nil {
		return model.HasilImpor{}, err
	}
	barisA, err := bacaCSV(berkasAnggota, "berkas_anggota", kolomWajibAnggota)
	if err != nil {
		return model.HasilImpor{}, err
	}
	hash, err := s.hashKataSandiImpor()
	if err != nil {
		return model.HasilImpor{}, err
	}

	hasil := model.HasilImpor{Gagal: []model.GagalImpor{}}
	proses := func(berkas string, baris []barisCSV, fn func(tx *sql.Tx, v map[string]string) (string, error)) error {
		return repository.DalamTx(ctx, s.db, func(tx *sql.Tx) error {
			for _, b := range baris {
				hasil.Diproses++
				alasan, err := s.barisDenganSavepoint(ctx, tx, func() (string, error) { return fn(tx, b.nilai) })
				if err != nil {
					return err
				}
				if alasan != "" {
					hasil.Gagal = append(hasil.Gagal, model.GagalImpor{Berkas: berkas, Baris: b.nomor, Alasan: alasan})
				} else {
					hasil.Berhasil++
				}
			}
			return nil
		})
	}

	if err := proses("berkas_kelompok", barisK, func(tx *sql.Tx, v map[string]string) (string, error) {
		return s.imporKelompok(ctx, tx, v, hash)
	}); err != nil {
		return model.HasilImpor{}, err
	}
	if err := proses("berkas_anggota", barisA, func(tx *sql.Tx, v map[string]string) (string, error) {
		return s.imporAnggota(ctx, tx, v, hash)
	}); err != nil {
		return model.HasilImpor{}, err
	}
	return hasil, nil
}

func (s *Service) barisDenganSavepoint(ctx context.Context, tx *sql.Tx, fn func() (string, error)) (string, error) {
	if _, err := tx.ExecContext(ctx, `SAVEPOINT baris_impor`); err != nil {
		return "", err
	}
	alasan, err := fn()
	if err != nil || alasan != "" {
		if _, rbErr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT baris_impor`); rbErr != nil {
			return "", rbErr
		}
		if err != nil {
			if _, unik := repository.PelanggaranUnik(err); unik {
				alasan = "data bentrok dengan data yang sudah ada"
			} else {
				s.log.WarnContext(ctx, "impor_baris_gagal", slog.String("error", err.Error()))
				alasan = "baris gagal disimpan"
			}
		}
		return alasan, nil
	}
	_, err = tx.ExecContext(ctx, `RELEASE SAVEPOINT baris_impor`)
	return "", err
}

func kosongJadiNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func cekWajib(v map[string]string, kolom []string) string {
	for _, k := range kolom {
		if v[k] == "" {
			return "kolom " + k + " kosong"
		}
	}
	return ""
}

func (s *Service) imporKelompok(ctx context.Context, tx *sql.Tx, v map[string]string, hash string) (string, error) {
	if alasan := cekWajib(v, kolomWajibKelompok); alasan != "" {
		return alasan, nil
	}
	dosen, err := repository.CariUserByKodeDosen(ctx, tx, v["pembimbing"])
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Sprintf("pembimbing %s tidak terdaftar", v["pembimbing"]), nil
	}
	if err != nil {
		return "", err
	}

	var mitraID *string
	if email := strings.ToLower(v["email_mitra"]); email != "" {
		if !strings.Contains(email, "@") {
			return "email_mitra tidak valid", nil
		}
		u, err := repository.CariUserByEmail(ctx, tx, email)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			nama := v["mentor_industri"]
			if nama == "" {
				nama = email
			}
			id, err := repository.TambahUser(ctx, tx, repository.UserBaru{
				Email: email, PasswordHash: hash, Nama: nama, Peran: string(model.PeranMitra),
			})
			if err != nil {
				return "", err
			}
			mitraID = &id
		case err != nil:
			return "", err
		case u.Peran != string(model.PeranMitra):
			return fmt.Sprintf("email_mitra %s bukan akun mitra", email), nil
		default:
			mitraID = &u.ID
		}
	}

	return "", repository.SimpanKelompok(ctx, tx, repository.KelompokBaru{
		Kode:            v["kode_kelompok"],
		Nama:            v["nama"],
		KodeProyek:      v["kode_proyek"],
		NamaProyek:      v["nama_proyek"],
		MitraPerusahaan: kosongJadiNil(v["mitra_perusahaan"]),
		MentorIndustri:  kosongJadiNil(v["mentor_industri"]),
		PembimbingKode:  dosen.KodeDosen.String,
		MitraUserID:     mitraID,
	})
}

func (s *Service) imporAnggota(ctx context.Context, tx *sql.Tx, v map[string]string, hash string) (string, error) {
	if alasan := cekWajib(v, kolomWajibAnggota); alasan != "" {
		return alasan, nil
	}
	kode, nrp, nama := v["kode_kelompok"], v["nrp"], v["nama"]
	ada, err := repository.KelompokAda(ctx, tx, kode)
	if err != nil {
		return "", err
	}
	if !ada {
		return fmt.Sprintf("kode_kelompok %s tidak ada", kode), nil
	}

	u, err := repository.CariUserByNRP(ctx, tx, nrp)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := repository.TambahUser(ctx, tx, repository.UserBaru{
			Email:        strings.ToLower(nrp) + "@" + DomainEmailMahasiswa,
			PasswordHash: hash,
			Nama:         nama,
			Peran:        string(model.PeranMahasiswa),
			NRP:          &nrp,
		}); err != nil {
			return "", err
		}
	case err != nil:
		return "", err
	case u.Peran != string(model.PeranMahasiswa):
		return fmt.Sprintf("nrp %s bukan akun mahasiswa", nrp), nil
	}

	lama, err := repository.KelompokDariNRP(ctx, tx, nrp)
	if err != nil {
		return "", err
	}
	if lama != "" && lama != kode {
		return fmt.Sprintf("nrp %s sudah terdaftar di kelompok %s", nrp, lama), nil
	}
	return "", repository.TambahAnggota(ctx, tx, kode, nrp, nama)
}
