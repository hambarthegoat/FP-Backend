import { NavLink, Outlet, useNavigate } from 'react-router'
import type { Peran } from '../api/types'
import { useSesi } from '../stores/session'

interface MenuItem {
  ke: string
  label: string
  peran: Peran[]
}

const SEMUA: Peran[] = ['mahasiswa', 'dosen', 'mitra', 'koordinator']

const MENU: MenuItem[] = [
  { ke: '/kelompok', label: 'Kelompok', peran: SEMUA },
  { ke: '/rekap', label: 'Rekap', peran: ['koordinator', 'dosen'] },
  { ke: '/impor', label: 'Impor CSV', peran: ['koordinator'] },
  { ke: '/notifikasi', label: 'Notifikasi', peran: SEMUA },
]

export function AppLayout() {
  const pengguna = useSesi((s) => s.pengguna)
  const keluar = useSesi((s) => s.keluar)
  const navigate = useNavigate()
  const menu = MENU.filter((m) => pengguna && m.peran.includes(pengguna.peran))

  function handleKeluar() {
    keluar()
    navigate('/login', { replace: true })
  }

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3">
          <span className="font-semibold">Berita Acara Sprint Review</span>
          <nav aria-label="Menu utama" className="flex flex-wrap gap-1">
            {menu.map((m) => (
              <NavLink
                key={m.ke}
                to={m.ke}
                className={({ isActive }) =>
                  `rounded-md px-3 py-1.5 text-sm ${isActive ? 'bg-blue-50 font-medium text-blue-700' : 'text-slate-700 hover:bg-slate-100'}`
                }
              >
                {m.label}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-3 text-sm">
            {pengguna && (
              <span className="text-slate-600">
                {pengguna.nama} <span className="text-slate-400">({pengguna.peran})</span>
              </span>
            )}
            <button
              type="button"
              onClick={handleKeluar}
              className="rounded-md border border-slate-300 px-3 py-1.5 hover:bg-slate-100"
            >
              Keluar
            </button>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}
