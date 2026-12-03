import type { RangoAnalitica } from "../../api/analitica";
import {
  EstadoCargando,
  EstadoError,
  EstadoVacio,
  formatearClp,
  formatearFechaHora,
  useRanking,
} from "../analitica-comun";

interface Props {
  rango: RangoAnalitica;
  limite?: number;
}

export function Ranking({ rango, limite = 10 }: Props) {
  const consulta = useRanking(rango, limite);
  const error =
    consulta.error instanceof Error
      ? consulta.error.message
      : "No se pudo cargar el ranking.";

  return (
    <section className="rounded-2xl border border-slate-200 bg-slate-50 p-5 shadow-sm sm:p-6">
      <div className="mb-4 flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-xl font-semibold text-slate-900">
            Ranking de productos
          </h2>
          <p className="mt-1 text-sm text-slate-600">
            Productos más vendidos por unidades en el período seleccionado.
          </p>
        </div>
        {consulta.data ? (
          <span className="text-xs text-slate-500">
            Calculado el {formatearFechaHora(consulta.data.calculadoEn)}
          </span>
        ) : null}
      </div>

      {consulta.isPending ? (
        <EstadoCargando mensaje="Cargando ranking..." />
      ) : null}

      {consulta.isError ? (
        <EstadoError
          mensaje={error}
          alReintentar={() => void consulta.refetch()}
          reintentando={consulta.isFetching}
        />
      ) : null}

      {consulta.isSuccess ? (
        <div className="space-y-4">
          <dl className="grid gap-3 sm:grid-cols-3">
            <DatoResumen
              titulo="Ventas consideradas"
              valor={consulta.data.ventasConsideradas}
            />
            <DatoResumen
              titulo="Unidades vendidas"
              valor={consulta.data.unidadesConsideradas}
            />
            <DatoResumen
              titulo="Líneas omitidas"
              valor={consulta.data.omitidos}
            />
          </dl>

          {consulta.data.productos.length === 0 ? (
            <EstadoVacio mensaje="No hay ventas de productos elegibles en este período." />
          ) : (
            <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white shadow-sm">
              <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
                <thead className="bg-slate-100 text-xs uppercase tracking-wide text-slate-500">
                  <tr>
                    <th scope="col" className="px-4 py-3">
                      #
                    </th>
                    <th scope="col" className="px-4 py-3">
                      Producto
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Unidades
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Ingresos
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Líneas
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {consulta.data.productos.map((producto) => (
                    <tr key={producto.productoId}>
                      <td className="px-4 py-3 font-semibold text-slate-500">
                        {producto.posicion}
                      </td>
                      <td className="px-4 py-3">
                        <p className="font-medium text-slate-900">
                          {producto.nombre}
                        </p>
                        <p className="text-xs text-slate-500">{producto.sku}</p>
                      </td>
                      <td className="px-4 py-3 text-right font-medium text-slate-900">
                        {producto.unidades}
                      </td>
                      <td className="px-4 py-3 text-right text-slate-700">
                        {formatearClp(producto.ingresos)}
                      </td>
                      <td className="px-4 py-3 text-right text-slate-500">
                        {producto.lineas}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      ) : null}
    </section>
  );
}

function DatoResumen({ titulo, valor }: { titulo: string; valor: number }) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm">
      <dt className="text-xs font-semibold uppercase tracking-wide text-slate-500">
        {titulo}
      </dt>
      <dd className="mt-1 text-lg font-semibold text-slate-900">{valor}</dd>
    </div>
  );
}
