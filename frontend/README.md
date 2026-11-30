# Frontend: Berita Acara Sprint Review (Tim 4-A)

Antarmuka web Modul 4 MyIF Capstone. React + TypeScript (Vite, `strict`), Tailwind CSS,
React Router (`createHashRouter`), Zustand, React Hook Form + Zod, Vitest + React Testing Library + MSW.
Rancangan lengkapnya ada di `ProposalFE_4-A.pdf`.

## Prasyarat

Node.js 20+ dan npm. Semua perintah di bawah dijalankan di folder `frontend/`.

```bash
npm install
cp .env.example .env.local   # tidak di-commit
```

## Menjalankan dengan mock (tanpa backend)

Kosongkan `API_TARGET` di `.env.local`, lalu jalankan di dua terminal:

```bash
npm run mock   # Prism menyajikan contoh dari ../openapi.yaml di http://localhost:4010
npm run dev    # http://localhost:5173, /api diteruskan ke mock
```

## Menjalankan dengan backend sungguhan

Nyalakan backend dari akar repositori (`docker compose up -d --build`), isi
`API_TARGET=http://localhost:8107` di `.env.local`, lalu `npm run dev`.
Akun seed fiktif tercantum di `../README.md`.

Selama pengembangan browser hanya berbicara dengan server Vite (proxy `/api`), jadi CORS tidak diperlukan.

## Menyajikan hasil build (FE_PORT 3107)

```bash
VITE_API_URL=http://localhost:8107 npm run build
cd .. && docker compose --profile frontend up -d frontend   # http://localhost:3107/#/login
```

Hasil build memanggil API langsung di `VITE_API_URL` (nilai publik, bukan rahasia), sehingga backend
harus mengizinkan asal `http://localhost:3107` lewat CORS. Per checkpoint 1 backend belum menangani CORS;
ini diajukan ke tim backend, tidak ditambal di frontend.

## Skrip

| Perintah | Kegunaan |
|---|---|
| `npm run dev` | Server pengembangan Vite |
| `npm run mock` | Mock Prism dari `../openapi.yaml` |
| `npm run gen:api` | Bangkitkan ulang `src/api/schema.ts` dari kontrak |
| `npm run build` | `tsc -b` lalu `vite build` ke `dist/` |
| `npm run lint` | oxlint |
| `npm test` | Vitest sekali jalan (`npm run test:watch` untuk mode pantau) |

`openapi-typescript` dan Prism dijalankan lewat `npx`, bukan dependensi, karena `openapi-typescript`
masih meminta TypeScript 5 sedangkan proyek memakai TypeScript 7.

## Bila kontrak berubah

Setelah PR `openapi.yaml` digabung: `npm run gen:api`, lalu `npm run build`. Galat `tsc -b`
menunjukkan komponen dan hook yang terdampak. Respons yang berbeda dari kontrak dilaporkan sebagai
bug kontrak, tidak ditambal di UI.

## Struktur

```
src/api/          klien bertipe (client.ts), tipe dari kontrak (schema.ts, types.ts), fungsi per sumber daya
src/features/     halaman per fitur: auth, kelompok, sprint-review, berita-acara, rekap, notifikasi
src/components/   komponen UI bersama
src/hooks/        useFetch (AbortController)
src/stores/       sesi Zustand (persist ke sessionStorage)
src/routes/       router hash, layout, penjaga login dan peran, errorElement
src/lib/          utilitas (format waktu WIB)
src/test/         setup Vitest dan server MSW
```

Komponen tidak memanggil `fetch` langsung; semua lewat `src/api/client.ts`.
Rute mengikuti proposal FE bagian B. Layar yang belum dibangun masih memakai `<Placeholder>`
di `src/routes/routes.tsx`.
