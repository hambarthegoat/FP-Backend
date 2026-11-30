import { Navigate, type RouteObject } from 'react-router'
import { Placeholder } from '../components/Placeholder'
import { StatusPage } from '../components/StatusPage'
import { LoginPage } from '../features/auth/LoginPage'
import { AppLayout } from './AppLayout'
import { RequireAuth, RequireRole } from './guards'
import { RouteError } from './RouteError'

// Peta rute mengikuti proposal FE bagian B. Ganti <Placeholder> dengan halaman fitur.
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage />, errorElement: <RouteError /> },
  {
    element: <RequireAuth />,
    errorElement: <RouteError />,
    children: [
      {
        path: '/berita-acara/:id/cetak',
        element: <Placeholder id="M4-11" judul="Tampilan siap cetak" endpoint={['GET /api/v1/berita-acara/{id}']} />,
      },
      {
        path: '/',
        element: <AppLayout />,
        children: [
          { index: true, element: <Navigate to="/kelompok" replace /> },
          {
            path: 'kelompok',
            element: <Placeholder id="M4-01" judul="Daftar kelompok" endpoint={['GET /api/v1/kelompok']} />,
          },
          {
            path: 'kelompok/:kode',
            element: (
              <Placeholder
                id="M4-02"
                judul="Detail kelompok dan sprint review"
                endpoint={['GET /api/v1/kelompok/{kode}/sprint-review', 'POST /api/v1/kelompok/{kode}/sprint-review']}
              />
            ),
          },
          {
            path: 'berita-acara/:id',
            element: (
              <Placeholder
                id="M4-05 · M4-06 · M4-07 · M4-12"
                judul="Detail berita acara"
                endpoint={[
                  'GET /api/v1/berita-acara/{id}',
                  'POST /api/v1/berita-acara/{id}/ajukan',
                  'POST /api/v1/berita-acara/{id}/umpan-balik',
                  'POST /api/v1/berita-acara/{id}/keputusan',
                  'POST /api/v1/berita-acara/{id}/buka-kembali',
                  'GET /api/v1/berita-acara/{id}/verifikasi',
                ]}
              />
            ),
          },
          {
            path: 'berita-acara/:id/riwayat',
            element: (
              <Placeholder
                id="M4-08"
                judul="Riwayat status dan arsip versi"
                endpoint={['GET /api/v1/berita-acara/{id}/versi', 'GET /api/v1/berita-acara/{id}/riwayat']}
              />
            ),
          },
          {
            path: 'notifikasi',
            element: <Placeholder id="M4-10" judul="Notifikasi" endpoint={['GET /api/v1/notifikasi']} />,
          },
          {
            element: <RequireRole peran={['mahasiswa']} />,
            children: [
              {
                path: 'berita-acara/:id/ubah',
                element: (
                  <Placeholder
                    id="M4-03 · M4-04"
                    judul="Formulir draf berita acara"
                    endpoint={[
                      'GET /api/v1/berita-acara/{id}',
                      'PUT /api/v1/berita-acara/{id}',
                      'POST /api/v1/berita-acara/{id}/tindak-lanjut',
                      'PATCH /api/v1/tindak-lanjut/{id}',
                    ]}
                  />
                ),
              },
            ],
          },
          {
            element: <RequireRole peran={['koordinator', 'dosen']} />,
            children: [
              {
                path: 'rekap',
                element: (
                  <Placeholder
                    id="M4-09"
                    judul="Rekap kepatuhan"
                    endpoint={['GET /api/v1/rekap', 'GET /api/v1/rekap/ekspor']}
                  />
                ),
              },
            ],
          },
          {
            element: <RequireRole peran={['koordinator']} />,
            children: [
              {
                path: 'impor',
                element: <Placeholder id="M4-01" judul="Impor CSV kelompok" endpoint={['POST /api/v1/kelompok/impor']} />,
              },
            ],
          },
          {
            path: 'tidak-berhak',
            element: <StatusPage judul="Tidak berhak" pesan="Anda tidak berhak membuka halaman ini." />,
          },
          {
            path: '*',
            element: (
              <StatusPage
                judul="Tidak ditemukan"
                pesan="Halaman yang Anda cari tidak ada."
                tautan={{ ke: '/kelompok', label: 'Ke daftar kelompok' }}
              />
            ),
          },
        ],
      },
    ],
  },
]
