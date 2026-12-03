# AI-LOG

Catatan setiap bantuan AI, sesuai ketentuan proposal bagian J. Setiap anggota wajib dapat menjelaskan kode yang dikumpulkan.

| Tanggal | Alat | Anggota | Bantuan | Bagian yang terdampak | Ditinjau oleh |
|---|---|---|---|---|---|
| 30-11-2026 | Claude Code | Ilham | Menyusun kerangka implementasi checkpoint 1 dari proposal & openapi.yaml: scaffold modul Go, skema SQL & lapisan repository, sprint review, draf dengan kunci optimistis, transaksi pengajuan, endpoint HTTP & entrypoint server, tes integrasi, Docker Compose, dan README | `.env.example`, `go.mod`, `internal/apperr/`, `internal/clock/`, `internal/config/`, `internal/model/`, `migrations/`, `internal/repository/`, `internal/service/berita_acara.go`, `internal/service/validasi.go`, `internal/handler/`, `cmd/`, `Dockerfile`, `docker-compose.yml`, `README.md` | _(isi setelah ditinjau tim)_ |
| 30-11-2026 | Claude Code | Danen | Implementasi login JWT, middleware autentikasi & peran, pemeriksaan kepemilikan data, impor CSV dan daftar kelompok per peran | `internal/token/`, `internal/middleware/`, `internal/service/auth.go`, `internal/service/service.go`, `internal/service/kelompok.go`, `internal/repository/kelompok.go`, `internal/seeding/`, `seed/` | |
| 30-11-2026 | Claude Code | Safeq | Implementasi kode skema SQL, sprint review berurutan, draf dengan kunci optimistis, dan transaksi pengajuan berita acara | `backend/migrations/`, `backend/internal/repository/berita_acara.go`, `backend/internal/service/berita_acara.go`, `backend/internal/service/validasi.go` | |
| 30-11-2026 | Claude Code | Danen | Menyiapkan kerangka frontend: proyek Vite React TS, klien API bertipe dari openapi.yaml, store sesi, useFetch dengan AbortController, router hash dengan penjaga login dan peran, halaman login, tes Vitest/MSW, profil frontend di Docker Compose | `frontend/`, `docker-compose.yml`, `.env.example`, `README.md` | |
