import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import type { LoginResponse } from '../api/types'

export const loginBerhasil: LoginResponse = {
  token: 'token-uji',
  kedaluwarsa_pada: '2099-01-01T00:00:00+07:00',
  pengguna: {
    id: '00000000-0000-0000-0000-000000000001',
    nama: 'Rina Mahasiswa',
    email: 'rina.mahasiswa@contoh.ac.id',
    peran: 'mahasiswa',
    nrp: '5025990001',
    kode_dosen: null,
  },
}

export const handlers = [
  http.post('*/api/v1/auth/login', async ({ request }) => {
    const isi = (await request.json()) as { email: string; kata_sandi: string }
    if (isi.email === 'rina.mahasiswa@contoh.ac.id' && isi.kata_sandi === 'rahasia123') {
      return HttpResponse.json(loginBerhasil)
    }
    return HttpResponse.json(
      { error: { kode: 'KREDENSIAL_SALAH', pesan: 'Email atau kata sandi salah', detail: null } },
      { status: 401 },
    )
  }),
]

export const server = setupServer(...handlers)
