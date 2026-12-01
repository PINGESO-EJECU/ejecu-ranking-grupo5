import { useState, type FormEvent } from 'react'
import { RankingProductos } from '../componentes/ranking-productos/RankingProductos'
import { MargenProductos } from '../componentes/margen-productos/MargenProductos'
import { RentabilidadTotal } from '../componentes/rentabilidad-total/RentabilidadTotal'
import { fechaCL } from './formato'
import { periodoInicial, validarPeriodo } from './periodo'

export function PaginaRentabilidad({
  baseUrl,
  modoDemo,
}: {
  baseUrl: string
  modoDemo: boolean
}) {
  const [filtros, fijarFiltros] = useState(() => ({
    ...periodoInicial(modoDemo),
    limite: 10,
    incluir_porcentaje: false,
  }))
  const [errorFiltro, fijarError] = useState<string>()
  const { desde, hasta, limite, incluir_porcentaje } = filtros

  function aplicar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const datos = new FormData(evento.currentTarget)
    const periodo = {
      desde: String(datos.get('desde') ?? ''),
      hasta: String(datos.get('hasta') ?? ''),
    }
    const error = validarPeriodo(periodo)
    const limite = Number(datos.get('limite'))
    if (error || !Number.isInteger(limite) || limite < 1 || limite > 100) {
      fijarError(error ?? 'El límite debe ser un entero entre 1 y 100.')
      return
    }
    fijarError(undefined)
    fijarFiltros({
      ...periodo,
      limite,
      incluir_porcentaje: datos.has('incluir_porcentaje'),
    })
  }

  return (
    <main className="mx-auto max-w-5xl space-y-5 px-4 py-8">
      <header className="space-y-2">
        <h1 className="text-3xl font-bold tracking-tight">Ranking y rentabilidad</h1>
        {modoDemo && (
          <p className="text-sm text-slate-600">Modo demostración con datos simulados.</p>
        )}
      </header>
      <form
        aria-label="Filtros de rentabilidad"
        className="flex flex-wrap items-end gap-4 rounded-xl border border-slate-200 bg-white p-4"
        onSubmit={aplicar}
      >
        <label className="grid gap-1 text-sm font-medium">
          Desde
          <input
            className="rounded border border-slate-300 px-2 py-1.5"
            type="date"
            name="desde"
            defaultValue={desde}
            required
          />
        </label>
        <label className="grid gap-1 text-sm font-medium">
          Hasta
          <input
            className="rounded border border-slate-300 px-2 py-1.5"
            type="date"
            name="hasta"
            defaultValue={hasta}
            required
          />
        </label>
        <label className="grid gap-1 text-sm font-medium">
          Límite del ranking
          <input
            className="w-28 rounded border border-slate-300 px-2 py-1.5"
            type="number"
            name="limite"
            min="1"
            max="100"
            step="1"
            defaultValue={limite}
            required
          />
        </label>
        <label className="flex items-center gap-2 py-2 text-sm">
          <input
            type="checkbox"
            name="incluir_porcentaje"
            defaultChecked={incluir_porcentaje}
          />{' '}
          Mostrar porcentaje
        </label>
        <button
          className="rounded bg-slate-900 px-3 py-2 text-sm font-medium text-white"
          type="submit"
        >
          Aplicar filtros
        </button>
        {errorFiltro && (
          <p role="alert" className="basis-full text-sm text-red-800">
            {errorFiltro}
          </p>
        )}
      </form>
      <p className="text-sm text-slate-600">
        Período consultado: <time dateTime={desde}>{fechaCL(desde)}</time> al{' '}
        <time dateTime={hasta}>{fechaCL(hasta)}</time>
      </p>
      <RankingProductos baseUrl={baseUrl} filtros={{ desde, hasta, limite }} />
      <MargenProductos baseUrl={baseUrl} filtros={{ desde, hasta, incluir_porcentaje }} />
      <RentabilidadTotal baseUrl={baseUrl} filtros={{ desde, hasta }} />
    </main>
  )
}
