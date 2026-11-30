import { useParams } from 'react-router'

interface Props {
  id: string
  judul: string
  endpoint: string[]
}

/** Penanda layar yang belum dibangun; diganti komponen fitur di src/features/. */
export function Placeholder({ id, judul, endpoint }: Props) {
  const params = useParams()
  return (
    <section className="space-y-3">
      <p className="text-sm font-medium text-blue-700">{id}</p>
      <h1 className="text-xl font-semibold text-slate-900">{judul}</h1>
      {Object.keys(params).length > 0 && (
        <p className="text-sm text-slate-600">
          Parameter:{' '}
          {Object.entries(params)
            .map(([k, v]) => `${k}=${v}`)
            .join(', ')}
        </p>
      )}
      <div className="rounded-md border border-dashed border-slate-300 p-4 text-sm text-slate-600">
        <p className="mb-2">Belum dibangun. Endpoint dari kontrak:</p>
        <ul className="list-inside list-disc font-mono">
          {endpoint.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      </div>
    </section>
  )
}
