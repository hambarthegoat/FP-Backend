import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { Navigate, useLocation, useNavigate, type Location } from 'react-router'
import { z } from 'zod'
import { login } from '../../api/auth'
import { ApiError } from '../../api/client'
import { adaSesi, useSesi } from '../../stores/session'

const skema = z.object({
  email: z.email('Format email tidak valid'),
  kata_sandi: z.string().min(1, 'Kata sandi wajib diisi'),
})

type Isian = z.infer<typeof skema>

const JEDA_429_MS = 30_000

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const dari = (location.state as { dari?: Location } | null)?.dari
  const tujuan = dari ? `${dari.pathname}${dari.search}` : '/'

  const sesi = useSesi()
  const [galatUmum, setGalatUmum] = useState<string | null>(null)
  const [dibatasi, setDibatasi] = useState(false)

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<Isian>({ resolver: zodResolver(skema) })

  useEffect(() => {
    if (!dibatasi) return
    const t = setTimeout(() => setDibatasi(false), JEDA_429_MS)
    return () => clearTimeout(t)
  }, [dibatasi])

  if (adaSesi(sesi)) return <Navigate to={tujuan} replace />

  async function onSubmit(isian: Isian) {
    setGalatUmum(null)
    try {
      const res = await login(isian)
      sesi.masuk(res)
      navigate(tujuan, { replace: true })
    } catch (err) {
      if (!(err instanceof ApiError)) {
        setGalatUmum('Terjadi kesalahan. Coba lagi.')
        return
      }
      if (err.status === 422 && err.detailField.length > 0) {
        for (const d of err.detailField) {
          if (d.field === 'email' || d.field === 'kata_sandi') setError(d.field, { message: d.pesan }, { shouldFocus: true })
        }
        return
      }
      if (err.status === 429) {
        setDibatasi(true)
        setGalatUmum('Terlalu banyak percobaan, coba lagi sebentar lagi.')
        return
      }
      setGalatUmum(err.message)
    }
  }

  const pesan = galatUmum ?? sesi.alasanKeluar

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 p-4">
      <form
        onSubmit={handleSubmit(onSubmit)}
        noValidate
        className="w-full max-w-sm space-y-4 rounded-lg border border-slate-200 bg-white p-6 shadow-sm"
      >
        <div>
          <h1 className="text-xl font-semibold text-slate-900">Masuk</h1>
          <p className="text-sm text-slate-600">Berita Acara Sprint Review · MyIF Capstone</p>
        </div>

        {pesan && (
          <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">
            {pesan}
          </p>
        )}

        <div className="space-y-1">
          <label htmlFor="email" className="block text-sm font-medium text-slate-800">
            Email
          </label>
          <input
            id="email"
            type="email"
            autoComplete="username"
            aria-invalid={!!errors.email}
            aria-describedby={errors.email ? 'email-galat' : undefined}
            className="w-full rounded-md border border-slate-300 px-3 py-2"
            {...register('email')}
          />
          {errors.email && (
            <p id="email-galat" className="text-sm text-red-700">
              {errors.email.message}
            </p>
          )}
        </div>

        <div className="space-y-1">
          <label htmlFor="kata_sandi" className="block text-sm font-medium text-slate-800">
            Kata sandi
          </label>
          <input
            id="kata_sandi"
            type="password"
            autoComplete="current-password"
            aria-invalid={!!errors.kata_sandi}
            aria-describedby={errors.kata_sandi ? 'kata-sandi-galat' : undefined}
            className="w-full rounded-md border border-slate-300 px-3 py-2"
            {...register('kata_sandi')}
          />
          {errors.kata_sandi && (
            <p id="kata-sandi-galat" className="text-sm text-red-700">
              {errors.kata_sandi.message}
            </p>
          )}
        </div>

        <button
          type="submit"
          disabled={isSubmitting || dibatasi}
          className="w-full rounded-md bg-blue-600 px-4 py-2 font-medium text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {isSubmitting ? 'Memproses…' : 'Masuk'}
        </button>
      </form>
    </main>
  )
}
