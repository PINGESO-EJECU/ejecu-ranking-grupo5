import { pesosCL, porcentajeCL } from '../../rentabilidad/formato'
import { PanelConsulta } from '../../rentabilidad/PanelConsulta'
import type { ConsultaMargenProductos } from './margen-productos.api'
import { useMargenProductos } from './use-margen-productos'

export function MargenProductos({
  baseUrl,
  filtros,
}: {
  baseUrl: string
  filtros: ConsultaMargenProductos
}) {
  const { data, error, isPending, refetch } = useMargenProductos(baseUrl, filtros)
  return (
    <PanelConsulta
      titulo="Margen por producto"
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
                  Producto
                </th>
                <th scope="col" className="p-2 text-right">
                  Ingresos
                </th>
                <th scope="col" className="p-2 text-right">
                  Costos
                </th>
                <th scope="col" className="p-2 text-right">
                  Margen
                </th>
                {filtros.incluir_porcentaje && (
                  <th scope="col" className="p-2 text-right">
                    % de margen
                  </th>
                )}
              </tr>
            </thead>
            <tbody>
              {data.map((fila) => (
                <tr
                  key={fila.producto_id}
                  className="border-b border-slate-100 last:border-0"
                >
                  <th scope="row" className="p-2 font-medium">
                    {fila.nombre}
                  </th>
                  <td className="p-2 text-right tabular-nums">
                    {pesosCL(fila.ingresos_clp)}
                  </td>
                  <td className="p-2 text-right tabular-nums">
                    {pesosCL(fila.costos_clp)}
                  </td>
                  <td className="p-2 text-right font-medium tabular-nums">
                    {fila.margen_clp === null
                      ? 'No calculable'
                      : pesosCL(fila.margen_clp)}
                  </td>
                  {filtros.incluir_porcentaje && (
                    <td className="p-2 text-right tabular-nums">
                      {porcentajeCL(fila.margen_porcentaje)}
                    </td>
                  )}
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
