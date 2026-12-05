# MyIF Capstone — Modul 4 Berita Acara Sprint Review (Tim 4-A)

Backend Go (`net/http`, `database/sql` + pgx) dan PostgreSQL 16. Kontrak API ada di [openapi.yaml](openapi.yaml).

## Status: Checkpoint 1 (minggu 2)

| Sudah | Endpoint |
|---|---|
| Kesehatan layanan | `GET /healthz` |
| Login JWT (BASE-01) | `POST /api/v1/auth/login` |
| Impor CSV kelompok & anggota (M4-01) | `POST /api/v1/kelompok/impor`, `GET /api/v1/kelompok` |
| Sprint review berurutan (M4-02) | `POST/GET /api/v1/kelompok/{kode}/sprint-review` |
| Draf berita acara dengan kunci optimistis (M4-03) | `GET/PUT /api/v1/berita-acara/{id}` |
| Pengajuan atomik + arsip versi + riwayat (M4-05, BASE-05) | `POST /api/v1/berita-acara/{id}/ajukan` |

Belum: tindak lanjut (M4-04), umpan balik & keputusan (M4-06), buka kembali (M4-07), endpoint versi/riwayat (M4-08),
rekap (M4-09), pekerja pengingat (M4-10), verifikasi SHA-256, rate limit login, dan seluruh target T5 lanjutan.

## Menjalankan (semua di Docker)

Yang dibutuhkan hanya Docker Desktop / Docker Engine dengan Compose v2. Go tidak perlu dipasang di host.

```powershell
Copy-Item .env.example .env   # lalu ganti semua nilai di .env
docker compose up --build -d --wait
```

- API: <http://localhost:8107> (ubah lewat `APP_PORT`).
- Database hanya ada di jaringan Docker internal `backend`, tidak membuka port ke host.
- Urutan start: `db` sehat → `seed` (migrasi + data fiktif, lalu keluar) → `app`.
- Migrasi (`backend/migrations/*.sql`) juga dijalankan otomatis oleh `app` saat start; aman dijalankan berulang.

Menghentikan dan menghapus data:

```powershell
docker compose down        # data DB tetap di volume
docker compose down -v     # hapus volume DB juga
```

## Tes

```powershell
docker compose --profile test run --rm test
```

Container `test` (golang:1.25) menjalankan `go test ./...` terhadap PostgreSQL terpisah (`db-test`, data di tmpfs,
jaringan internal), jadi data pengembangan tidak tersentuh. Tes integrasi dilewati bila `TEST_DATABASE_URL` tidak ada.

Yang diuji antara lain: AC-1 (nomor berurutan), AC-2 (review belum berlangsung), AC-3 (kelengkapan), AC-4 (tindak lanjut
belum ditinjau), AC-5 (terkunci setelah diajukan, arsip versi immutable), AC-6 (simpan draf paralel → tepat 1 sukses),
AC-8 (akses lintas kelompok → 403), pengajuan paralel, dan impor CSV.

## Akun seed (fiktif)

Semua akun seed dan akun hasil impor memakai kata sandi `IMPOR_KATA_SANDI_AWAL` dari `.env`.

| Peran | Email |
|---|---|
| koordinator | `koordinator@contoh.ac.id` |
| dosen DSN01 (K01) | `dosen.satu@contoh.ac.id` |
| dosen DSN02 (K02) | `dosen.dua@contoh.ac.id` |
| mitra K01 | `mentor.alfa@contoh.co.id` |
| mitra K02 | `mentor.beta@contoh.co.id` |
| mahasiswa | `{nrp}@student.contoh.ac.id`, mis. `5025990001@student.contoh.ac.id` |

## Format impor CSV

`berkas_kelompok`: `kode_kelompok,nama,pembimbing,kode_proyek,nama_proyek,mitra_perusahaan,mentor_industri,email_mitra`
(`pembimbing` = kode_dosen yang sudah terdaftar; akun mitra dibuat otomatis bila `email_mitra` belum ada).

`berkas_anggota`: `kode_kelompok,nrp,nama` (akun mahasiswa dibuat otomatis dengan email `{nrp}@student.contoh.ac.id`).

Tiap berkas diproses dalam satu transaksi; baris yang gagal dilaporkan di `gagal` tanpa membatalkan baris lain.

## Struktur

Monorepo: backend di `backend/`, frontend di `frontend/`. Berkas bersama (`docker-compose.yml`, `.env.example`,
`openapi.yaml`, `AI-LOG.md`) ada di akar repositori. Semua perintah `docker compose` dijalankan dari akar.

```
backend/
  cmd/server           entry point, graceful shutdown, -healthcheck untuk Docker
  cmd/seed             migrasi + data seed fiktif
  internal/config      pemuat env
  internal/handler     HTTP handler & router
  internal/middleware  request_id, log JSON, JWT, peran, pemulihan panic
  internal/service     aturan bisnis, mesin status, transaksi
  internal/repository  query SQL berparameter, transaksi, migrasi
  internal/clock       abstraksi waktu (FakeClock untuk tes)
  internal/token       JWT HS256
  migrations/          skrip SQL berurutan
  seed/                CSV seed fiktif
  Dockerfile, go.mod
frontend/              antarmuka web React + TypeScript (lihat frontend/README.md)
openapi.yaml           kontrak API (dipakai backend & frontend)
docker-compose.yml     db, seed, app, frontend, dan stack tes
```
