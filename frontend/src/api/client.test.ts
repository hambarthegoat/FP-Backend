import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { server } from '../test/server'
import { useSesi } from '../stores/session'
import { ApiError, PESAN_SESI_BERAKHIR, request } from './client'

describe('request', () => {
  it('mengirim token sebagai Authorization: Bearer', async () => {
    useSesi.setState({ token: 'abc' })
    let header: string | null = null
    server.use(
      http.get('*/api/v1/notifikasi', ({ request }) => {
        header = request.headers.get('Authorization')
        return HttpResponse.json({ data: [], total: 0 })
      }),
    )
    await request('/api/v1/notifikasi')
    expect(header).toBe('Bearer abc')
  })

  it('melempar ApiError dengan kode, pesan, dan detail field untuk 422', async () => {
    server.use(
      http.put('*/api/v1/berita-acara/1', () =>
        HttpResponse.json(
          {
            error: {
              kode: 'VALIDASI_GAGAL',
              pesan: 'Isian tidak valid',
              detail: [{ field: 'ringkasan_capaian', pesan: 'minimal 50 karakter' }],
            },
          },
          { status: 422 },
        ),
      ),
    )
    const galat = await request('/api/v1/berita-acara/1', { method: 'PUT', body: {} }).catch((e: unknown) => e)
    expect(galat).toBeInstanceOf(ApiError)
    expect((galat as ApiError).kode).toBe('VALIDASI_GAGAL')
    expect((galat as ApiError).detailField).toEqual([{ field: 'ringkasan_capaian', pesan: 'minimal 50 karakter' }])
  })

  it('mengakhiri sesi saat server menjawab 401', async () => {
    useSesi.setState({ token: 'kedaluwarsa', pengguna: null })
    server.use(
      http.get('*/api/v1/kelompok', () =>
        HttpResponse.json(
          { error: { kode: 'TIDAK_TERAUTENTIKASI', pesan: 'Token tidak valid', detail: null } },
          { status: 401 },
        ),
      ),
    )
    await expect(request('/api/v1/kelompok')).rejects.toMatchObject({ status: 401, kode: 'TIDAK_TERAUTENTIKASI' })
    expect(useSesi.getState().token).toBeNull()
    expect(useSesi.getState().alasanKeluar).toBe(PESAN_SESI_BERAKHIR)
  })

  it('mengubah kegagalan jaringan menjadi ApiError JARINGAN', async () => {
    server.use(http.get('*/api/v1/rekap', () => HttpResponse.error()))
    await expect(request('/api/v1/rekap')).rejects.toMatchObject({ kode: 'JARINGAN' })
  })
})
