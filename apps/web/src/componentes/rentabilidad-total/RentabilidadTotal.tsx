import { pesosCL } from '../../rentabilidad/formato'
import { PanelConsulta } from '../../rentabilidad/PanelConsulta'
import type { ConsultaRentabilidadTotal } from './rentabilidad-total.api'
import { useRentabilidadTotal } from './use-rentabilidad-total'

export function RentabilidadTotal({
  baseUrl,
  filtros,
}: {
  baseUrl: string
  filtros: ConsultaRentabilidadTotal
}) {
  const { data, error, isPending, refetch } = useRentabilidadTotal(baseUrl, filtros)
  return (
    <PanelConsulta
      titulo="Rentabilidad total"
      pendiente={isPending}
      error={error}
      reintentar={() => void refetch()}
    >
      {data && (
        <>
          <dl className="grid gap-3 sm:grid-cols-3">
            {[
              ['Ingresos', pesosCL(data.ingresos_totales_clp)],
              ['Costos', pesosCL(data.costos_totales_clp)],
              [
                'Resultado',
                data.resultado_total_clp === null
                  ? 'No calculable'
                  : pesosCL(data.resultado_total_clp),
              ],
            ].map(([titulo, valor]) => (
              <div key={titulo} className="rounded-lg bg-slate-50 p-3">
                <dt className="text-sm text-slate-600">{titulo}</dt>
                <dd className="mt-1 font-semibold tabular-nums">{valor}</dd>
              </div>
            ))}
          </dl>
          {data.resultado_total_clp === null && (
            <p className="text-sm text-amber-900">
              El resultado del período está incompleto porque faltan costos.
            </p>
          )}
        </>
      )}
    </PanelConsulta>
  )
}
