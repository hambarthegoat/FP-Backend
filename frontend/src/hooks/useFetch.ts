// Custom hook pengambilan data dengan AbortController (proposal FE bagian E dan FT3):
// permintaan lama dibatalkan saat deps berubah atau komponen dilepas, sehingga
// respons usang tidak menimpa tampilan.
import { useCallback, useEffect, useRef, useState, type DependencyList } from 'react'
import { ApiError } from '../api/client'

interface Permintaan {
  deps: DependencyList
  putaran: number
}

interface Hasil<T> {
  /** Permintaan yang menghasilkan data/error ini. */
  untuk: Permintaan | null
  data: T | null
  error: ApiError | null
}

function samaDangkal(a: DependencyList, b: DependencyList): boolean {
  return a.length === b.length && a.every((v, i) => Object.is(v, b[i]))
}

export function useFetch<T>(fetcher: (signal: AbortSignal) => Promise<T>, deps: DependencyList) {
  const [putaran, setPutaran] = useState(0)
  const [permintaan, setPermintaan] = useState<Permintaan>({ deps, putaran })
  const [hasil, setHasil] = useState<Hasil<T>>({ untuk: null, data: null, error: null })

  // Deps berubah: buat permintaan baru saat render (bukan setState di effect).
  let aktif = permintaan
  if (permintaan.putaran !== putaran || !samaDangkal(permintaan.deps, deps)) {
    aktif = { deps, putaran }
    setPermintaan(aktif)
  }

  // fetcher terbaru dipakai effect tanpa menjadikannya pemicu muat ulang.
  const fetcherRef = useRef(fetcher)
  useEffect(() => {
    fetcherRef.current = fetcher
  })

  useEffect(() => {
    const ctrl = new AbortController()
    fetcherRef
      .current(ctrl.signal)
      .then((data) => {
        if (!ctrl.signal.aborted) setHasil({ untuk: permintaan, data, error: null })
      })
      .catch((err: unknown) => {
        if (ctrl.signal.aborted) return
        const error =
          err instanceof ApiError ? err : new ApiError(0, 'TIDAK_DIKETAHUI', 'Terjadi kesalahan. Coba lagi.')
        setHasil((h) => ({ untuk: permintaan, data: h.data, error }))
      })
    return () => ctrl.abort()
  }, [permintaan])

  const muatUlang = useCallback(() => setPutaran((n) => n + 1), [])
  const selesai = hasil.untuk === aktif

  return {
    /** Data terakhir yang berhasil dimuat; tetap tampil selama memuat ulang. */
    data: hasil.data,
    error: selesai ? hasil.error : null,
    loading: !selesai,
    muatUlang,
  }
}
