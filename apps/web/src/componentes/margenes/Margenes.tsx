import type { RangoAnalitica } from "../../api/analitica";
import {
  EstadoCargando,
  EstadoError,
  EstadoVacio,
  formatearBps,
  formatearClp,
  formatearFechaHora,
  TarjetaMetrica,
  useMargenes,
} from "../analitica-comun";

interface Props {
  rango: RangoAnalitica;
  limite?: number;
}

export function Margenes({ rango, limite = 50 }: Props) {
  const consulta = useMargenes(rango, limite);
  const error =
    consulta.error instanceof Error
      ? consulta.error.message
      : "No se pudieron cargar los márgenes.";

  return (
    <section className="rounded-2xl border border-slate-200 bg-slate-50 p-5 shadow-sm sm:p-6">
      <div className="mb-4 flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-xl font-semibold text-slate-900">Márgenes</h2>
          <p className="mt-1 text-sm text-slate-600">
            Margen por producto usando el costo histórico registrado en cada venta.
          </p>
        </div>
        {consulta.data ? (
          <span className="text-xs text-slate-500">
            Calculado el {formatearFechaHora(consulta.data.calculadoEn)}
          </span>
        ) : null}
      </div>

      {consulta.isPending ? (
        <EstadoCargando mensaje="Cargando márgenes..." />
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
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <TarjetaMetrica
              titulo="Ingresos"
              valor={formatearClp(consulta.data.totales.ingresos)}
            />
            <TarjetaMetrica
              titulo="Costo histórico"
              valor={formatearClp(consulta.data.totales.costo)}
            />
            <TarjetaMetrica
              titulo="Margen"
              valor={formatearClp(consulta.data.totales.margen)}
              destacada
            />
            <TarjetaMetrica
              titulo="Margen %"
              valor={formatearBps(consulta.data.totales.margenPorcentajeBps)}
            />
          </div>

          <p className="text-xs text-slate-500">
            {consulta.data.ventasConsideradas} ventas consideradas ·{" "}
            {consulta.data.unidadesConsideradas} unidades ·{" "}
            {consulta.data.omitidos} líneas omitidas
          </p>

          {consulta.data.productos.length === 0 ? (
            <EstadoVacio mensaje="No hay productos elegibles con margen en este período." />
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
                      Costo
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Margen
                    </th>
                    <th scope="col" className="px-4 py-3 text-right">
                      Margen %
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
                      <td className="px-4 py-3 text-right text-slate-700">
                        {producto.unidades}
                      </td>
                      <td className="px-4 py-3 text-right text-slate-700">
                        {formatearClp(producto.ingresos)}
                      </td>
                      <td className="px-4 py-3 text-right text-slate-700">
                        {formatearClp(producto.costo)}
                      </td>
                      <td
                        className={
                          producto.margen < 0
                            ? "px-4 py-3 text-right font-medium text-red-600"
                            : "px-4 py-3 text-right font-medium text-slate-900"
                        }
                      >
                        {formatearClp(producto.margen)}
                      </td>
                      <td className="px-4 py-3 text-right text-slate-500">
                        {formatearBps(producto.margenPorcentajeBps)}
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
