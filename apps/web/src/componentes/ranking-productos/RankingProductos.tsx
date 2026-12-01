import { enteroCL } from '../../rentabilidad/formato'
import { PanelConsulta } from '../../rentabilidad/PanelConsulta'
import type { ConsultaRankingProductos } from './ranking-productos.api'
import { useRankingProductos } from './use-ranking-productos'

export function RankingProductos({
  baseUrl,
  filtros,
}: {
  baseUrl: string
  filtros: ConsultaRankingProductos
}) {
  const { data, error, isPending, refetch } = useRankingProductos(baseUrl, filtros)
  return (
    <PanelConsulta
      titulo="Ranking por unidades vendidas"
      pendiente={isPending}
      error={error}
      reintentar={() => void refetch()}
    >
      {data?.length ? (
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b border-slate-200">
                <th scope="col" className="p-2">
                  Puesto
                </th>
                <th scope="col" className="p-2">
                  Producto
                </th>
                <th scope="col" className="p-2 text-right">
                  Unidades
                </th>
              </tr>
            </thead>
            <tbody>
              {data.map((fila) => (
                <tr
                  key={fila.producto_id}
                  className="border-b border-slate-100 last:border-0"
                >
                  <td className="p-2 tabular-nums">{fila.posicion}</td>
                  <th scope="row" className="p-2 font-medium">
                    {fila.nombre}
                  </th>
                  <td className="p-2 text-right tabular-nums">
                    {enteroCL.format(fila.unidades_vendidas)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p>No hay ventas en el período seleccionado.</p>
      )}
    </PanelConsulta>
  )
}
