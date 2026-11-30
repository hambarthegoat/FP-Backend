import { isRouteErrorResponse, useRouteError } from 'react-router'
import { StatusPage } from '../components/StatusPage'

/** errorElement (FE-03): galat render atau loader tidak boleh menjadi layar kosong. */
export function RouteError() {
  const error = useRouteError()
  if (isRouteErrorResponse(error) && error.status === 404) {
    return <StatusPage judul="Tidak ditemukan" pesan="Halaman yang Anda cari tidak ada." />
  }
  if (import.meta.env.DEV) console.error(error)
  return <StatusPage judul="Terjadi kesalahan" pesan="Halaman gagal dimuat. Muat ulang halaman atau kembali ke beranda." />
}
