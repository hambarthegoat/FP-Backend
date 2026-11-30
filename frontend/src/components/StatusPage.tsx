import { Link } from 'react-router'

interface Props {
  judul: string
  pesan: string
  tautan?: { ke: string; label: string }
}

/** Halaman status penuh: 403, 404, dan galat tak terduga. */
export function StatusPage({ judul, pesan, tautan = { ke: '/', label: 'Kembali ke beranda' } }: Props) {
  return (
    <main className="mx-auto flex min-h-[60vh] max-w-lg flex-col items-center justify-center gap-4 p-6 text-center">
      <h1 className="text-2xl font-semibold text-slate-900">{judul}</h1>
      <p className="text-slate-600">{pesan}</p>
      <Link to={tautan.ke} className="rounded-md bg-blue-600 px-4 py-2 text-white hover:bg-blue-700">
        {tautan.label}
      </Link>
    </main>
  )
}
