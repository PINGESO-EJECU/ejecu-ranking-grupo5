import type { ReactNode } from 'react'

export function PanelConsulta({
  titulo,
  pendiente,
  error,
  reintentar,
  children,
}: {
  titulo: string
  pendiente: boolean
  error: Error | null
  reintentar: () => void
  children: ReactNode
}) {
  return (
    <section className="space-y-4 rounded-xl border border-slate-200 bg-white p-5">
      <h2 className="text-lg font-semibold">{titulo}</h2>
      {pendiente ? (
        <p role="status">Consultando datos…</p>
      ) : error ? (
        <div role="alert" className="space-y-2 text-red-800">
          <p>{error.message}</p>
          <button type="button" className="rounded border px-3 py-1" onClick={reintentar}>
            Reintentar
          </button>
        </div>
      ) : (
        children
      )}
    </section>
  )
}
