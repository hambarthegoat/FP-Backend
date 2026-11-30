// Sesi (token, peran, nama) di Zustand, dipersist ke sessionStorage (proposal FE bagian E):
// bertahan saat refresh, hilang saat tab ditutup.
import { create } from 'zustand'
import { createJSONStorage, persist } from 'zustand/middleware'
import type { LoginResponse, Pengguna } from '../api/types'

interface SesiState {
  token: string | null
  kedaluwarsaPada: string | null
  pengguna: Pengguna | null
  /** Pesan untuk halaman login setelah sesi diakhiri paksa (mis. 401). */
  alasanKeluar: string | null
  masuk: (res: LoginResponse) => void
  keluar: (alasan?: string) => void
}

export const useSesi = create<SesiState>()(
  persist(
    (set) => ({
      token: null,
      kedaluwarsaPada: null,
      pengguna: null,
      alasanKeluar: null,
      masuk: (res) =>
        set({ token: res.token, kedaluwarsaPada: res.kedaluwarsa_pada, pengguna: res.pengguna, alasanKeluar: null }),
      keluar: (alasan) => set({ token: null, kedaluwarsaPada: null, pengguna: null, alasanKeluar: alasan ?? null }),
    }),
    {
      name: 'myif-m4-sesi',
      storage: createJSONStorage(() => sessionStorage),
      partialize: (s) => ({ token: s.token, kedaluwarsaPada: s.kedaluwarsaPada, pengguna: s.pengguna }),
    },
  ),
)

/**
 * Ada sesi bila token tersimpan. Kedaluwarsa tidak dicek di klien: server penegaknya,
 * dan jawaban 401 mengakhiri sesi lewat src/api/client.ts (proposal FE bagian D2).
 */
export function adaSesi(s: Pick<SesiState, 'token'>): boolean {
  return s.token !== null
}
