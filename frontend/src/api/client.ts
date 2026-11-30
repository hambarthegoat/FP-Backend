// Satu-satunya tempat yang memanggil fetch (FE-06). Komponen memakai fungsi per sumber daya
// di src/api/*.ts, bukan fetch langsung.
import { useSesi } from '../stores/session'
import type { DetailField, ErrorResponse } from './types'

const BASE_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/+$/, '')

export const PESAN_SESI_BERAKHIR = 'Sesi berakhir, silakan masuk lagi.'

export class ApiError extends Error {
  readonly status: number
  readonly kode: string
  readonly detail: ErrorResponse['error']['detail']

  constructor(status: number, kode: string, pesan: string, detail: ErrorResponse['error']['detail'] = null) {
    super(pesan)
    this.name = 'ApiError'
    this.status = status
    this.kode = kode
    this.detail = detail
  }

  /** Detail 422 berbentuk daftar { field, pesan }; kosong untuk kode lain. */
  get detailField(): DetailField[] {
    return Array.isArray(this.detail) ? this.detail : []
  }
}

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  query?: Record<string, string | number | boolean | undefined | null>
  signal?: AbortSignal
  /** false untuk endpoint tanpa token (login). Bawaan true. */
  auth?: boolean
  /** 'blob' untuk unduhan, mis. GET /rekap/ekspor. */
  responseType?: 'json' | 'blob'
}

function buatUrl(path: string, query?: RequestOptions['query']): string {
  const asal = BASE_URL || window.location.origin
  const url = new URL(`${asal}${path}`)
  for (const [k, v] of Object.entries(query ?? {})) {
    if (v !== undefined && v !== null && v !== '') url.searchParams.set(k, String(v))
  }
  return url.toString()
}

async function bacaGalat(res: Response): Promise<ApiError> {
  try {
    const isi = (await res.json()) as Partial<ErrorResponse>
    if (isi.error?.kode) {
      return new ApiError(res.status, isi.error.kode, isi.error.pesan, isi.error.detail ?? null)
    }
  } catch {
    // Badan bukan JSON (mis. 502 dari proxy); pakai pesan umum di bawah.
  }
  const pesan = res.status >= 500 ? 'Server sedang bermasalah. Coba lagi sebentar lagi.' : `Permintaan gagal (${res.status}).`
  return new ApiError(res.status, `HTTP_${res.status}`, pesan)
}

export async function request<T>(path: string, opsi: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, query, signal, auth = true, responseType = 'json' } = opsi
  const headers = new Headers({ Accept: responseType === 'json' ? 'application/json' : '*/*' })

  let isiBadan: BodyInit | undefined
  if (body instanceof FormData) {
    isiBadan = body
  } else if (body !== undefined) {
    headers.set('Content-Type', 'application/json')
    isiBadan = JSON.stringify(body)
  }

  const token = useSesi.getState().token
  if (auth && token) headers.set('Authorization', `Bearer ${token}`)

  let res: Response
  try {
    res = await fetch(buatUrl(path, query), { method, headers, body: isiBadan, signal })
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err
    throw new ApiError(0, 'JARINGAN', 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.')
  }

  if (!res.ok) {
    const galat = await bacaGalat(res)
    if (res.status === 401 && auth) useSesi.getState().keluar(PESAN_SESI_BERAKHIR)
    throw galat
  }

  if (res.status === 204) return undefined as T
  if (responseType === 'blob') return (await res.blob()) as T
  return (await res.json()) as T
}
