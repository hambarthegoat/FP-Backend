import { Navigate, Outlet, useLocation } from 'react-router'
import type { Peran } from '../api/types'
import { adaSesi, useSesi } from '../stores/session'

/** Rute terlindungi: tanpa sesi, arahkan ke /login lalu kembali ke halaman semula. */
export function RequireAuth() {
  const token = useSesi((s) => s.token)
  const location = useLocation()

  if (!adaSesi({ token })) return <Navigate to="/login" replace state={{ dari: location }} />
  return <Outlet />
}

/**
 * Menyaring tampilan berdasarkan peran. Ini hanya kenyamanan UI (FE-04);
 * server tetap penegak otorisasi dan 403 tetap ditangani di halaman.
 */
export function RequireRole({ peran }: { peran: Peran[] }) {
  const pengguna = useSesi((s) => s.pengguna)
  if (!pengguna || !peran.includes(pengguna.peran)) return <Navigate to="/tidak-berhak" replace />
  return <Outlet />
}
