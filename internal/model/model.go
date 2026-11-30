// Package model berisi tipe data bersama dan bentuk JSON sesuai openapi.yaml.
package model

import "time"

type Peran string

const (
	PeranMahasiswa   Peran = "mahasiswa"
	PeranDosen       Peran = "dosen"
	PeranMitra       Peran = "mitra"
	PeranKoordinator Peran = "koordinator"
)

func (p Peran) Valid() bool {
	switch p {
	case PeranMahasiswa, PeranDosen, PeranMitra, PeranKoordinator:
		return true
	}
	return false
}

// Principal adalah identitas pemanggil yang diambil dari JWT.
type Principal struct {
	UserID    string
	Peran     Peran
	NRP       string
	KodeDosen string
}

const (
	StatusDraf        = "draf"
	StatusDiajukan    = "diajukan"
	StatusDisetujui   = "disetujui"
	StatusPerluRevisi = "perlu_revisi"
)

type Kesehatan struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Pekerja  string `json:"pekerja"`
}

type Pengguna struct {
	ID        string  `json:"id"`
	Nama      string  `json:"nama"`
	Email     string  `json:"email"`
	Peran     Peran   `json:"peran"`
	NRP       *string `json:"nrp"`
	KodeDosen *string `json:"kode_dosen"`
}

type LoginResponse struct {
	Token           string    `json:"token"`
	KedaluwarsaPada time.Time `json:"kedaluwarsa_pada"`
	Pengguna        Pengguna  `json:"pengguna"`
}

type Anggota struct {
	NRP  string `json:"nrp"`
	Nama string `json:"nama"`
}

type Pembimbing struct {
	KodeDosen string `json:"kode_dosen"`
	Nama      string `json:"nama"`
}

type MitraRingkas struct {
	ID   string `json:"id"`
	Nama string `json:"nama"`
}

type Kelompok struct {
	KodeKelompok    string        `json:"kode_kelompok"`
	Nama            string        `json:"nama"`
	KodeProyek      string        `json:"kode_proyek"`
	NamaProyek      string        `json:"nama_proyek"`
	MitraPerusahaan *string       `json:"mitra_perusahaan"`
	MentorIndustri  *string       `json:"mentor_industri"`
	Pembimbing      Pembimbing    `json:"pembimbing"`
	Mitra           *MitraRingkas `json:"mitra"`
	Anggota         []Anggota     `json:"anggota"`
}

type HalamanKelompok struct {
	Data       []Kelompok `json:"data"`
	Halaman    int        `json:"halaman"`
	PerHalaman int        `json:"per_halaman"`
	Total      int        `json:"total"`
}

type GagalImpor struct {
	Berkas string `json:"berkas"`
	Baris  int    `json:"baris"`
	Alasan string `json:"alasan"`
}

type HasilImpor struct {
	Diproses int          `json:"diproses"`
	Berhasil int          `json:"berhasil"`
	Gagal    []GagalImpor `json:"gagal"`
}

type SprintReview struct {
	ID                string    `json:"id"`
	KodeKelompok      string    `json:"kode_kelompok"`
	Nomor             int       `json:"nomor"`
	Mulai             time.Time `json:"mulai"`
	Selesai           time.Time `json:"selesai"`
	TempatAtauTautan  string    `json:"tempat_atau_tautan"`
	BeritaAcaraID     string    `json:"berita_acara_id"`
	StatusBeritaAcara string    `json:"status_berita_acara"`
}

type ProgresAnggota struct {
	NRP         string `json:"nrp"`
	Nama        string `json:"nama,omitempty"`
	TaskSelesai string `json:"task_selesai"`
	TaskRencana string `json:"task_rencana"`
}

type Kehadiran struct {
	TipePeserta      string  `json:"tipe_peserta"`
	PesertaIdentitas *string `json:"peserta_identitas"`
	NamaPeserta      string  `json:"nama_peserta"`
	Mewakili         *string `json:"mewakili"`
	Hadir            bool    `json:"hadir"`
	Keterangan       *string `json:"keterangan"`
}

type IsiBeritaAcara struct {
	Agenda                  string           `json:"agenda"`
	RingkasanCapaian        string           `json:"ringkasan_capaian"`
	Kendala                 string           `json:"kendala"`
	DemoYangDiperlihatkan   string           `json:"demo_yang_diperlihatkan"`
	TautanBukti             string           `json:"tautan_bukti"`
	Keputusan               string           `json:"keputusan"`
	RencanaSprintBerikutnya string           `json:"rencana_sprint_berikutnya"`
	NotulisNRP              *string          `json:"notulis_nrp"`
	ProgresAnggota          []ProgresAnggota `json:"progres_anggota"`
	Kehadiran               []Kehadiran      `json:"kehadiran"`
}

type TindakLanjut struct {
	ID                   string  `json:"id"`
	Deskripsi            string  `json:"deskripsi"`
	PenanggungJawabNRP   string  `json:"penanggung_jawab_nrp"`
	Tenggat              string  `json:"tenggat"`
	Status               string  `json:"status"`
	CatatanStatus        *string `json:"catatan_status"`
	DitinjauPadaReviewID *string `json:"ditinjau_pada_review_id"`
	Terlambat            bool    `json:"terlambat"`
}

type SprintReviewRingkas struct {
	ID           string    `json:"id"`
	KodeKelompok string    `json:"kode_kelompok"`
	Nomor        int       `json:"nomor"`
	Mulai        time.Time `json:"mulai"`
	Selesai      time.Time `json:"selesai"`
}

type Identitas struct {
	NamaProyek      string  `json:"nama_proyek"`
	NamaTim         string  `json:"nama_tim"`
	MitraPerusahaan *string `json:"mitra_perusahaan"`
	MentorIndustri  *string `json:"mentor_industri"`
}

type BeritaAcara struct {
	IsiBeritaAcara
	ID                        string              `json:"id"`
	SprintReview              SprintReviewRingkas `json:"sprint_review"`
	Identitas                 Identitas           `json:"identitas"`
	Status                    string              `json:"status"`
	Versi                     int                 `json:"versi"`
	DraftVersion              int                 `json:"draft_version"`
	UmpanBalikPembimbing      string              `json:"umpan_balik_pembimbing"`
	UmpanBalikMitra           string              `json:"umpan_balik_mitra"`
	DisetujuiOleh             *string             `json:"disetujui_oleh"`
	DisetujuiPada             *time.Time          `json:"disetujui_pada"`
	TindakLanjut              []TindakLanjut      `json:"tindak_lanjut"`
	TindakLanjutPerluDitinjau []TindakLanjut      `json:"tindak_lanjut_perlu_ditinjau"`
	DiperbaruiPada            time.Time           `json:"diperbarui_pada"`
}

// SnapshotVersi adalah isi lengkap yang diarsipkan ke versi_berita_acara saat pengajuan.
type SnapshotVersi struct {
	IsiBeritaAcara
	SprintReview SprintReviewRingkas `json:"sprint_review"`
	Identitas    Identitas           `json:"identitas"`
	TindakLanjut []TindakLanjut      `json:"tindak_lanjut"`
}
