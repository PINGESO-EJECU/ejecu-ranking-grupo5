import type { RangoAnalitica } from "../../api/analitica";
import {
  EstadoCargando,
  EstadoError,
  formatearBps,
  formatearClp,
  formatearFechaHora,
  TarjetaMetrica,
  useRentabilidad,
} from "../analitica-comun";

interface Props {
  rango: RangoAnalitica;
}

export function Rentabilidad({ rango }: Props) {
  const consulta = useRentabilidad(rango);
  const error =
    consulta.error instanceof Error
      ? consulta.error.message
      : "No se pudo cargar la rentabilidad.";

  return (
    <section className="rounded-2xl border border-slate-200 bg-slate-50 p-5 shadow-sm sm:p-6">
      <div className="mb-4 flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-xl font-semibold text-slate-900">Rentabilidad</h2>
          <p className="mt-1 text-sm text-slate-600">
            Resultado consolidado del período: ingresos, costo histórico y margen.
          </p>
        </div>
        {consulta.data ? (
          <span className="text-xs text-slate-500">
            Calculado el {formatearFechaHora(consulta.data.calculadoEn)}
          </span>
        ) : null}
      </div>

      {consulta.isPending ? (
        <EstadoCargando mensaje="Calculando rentabilidad..." />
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
              valor={formatearClp(consulta.data.ingresos)}
            />
            <TarjetaMetrica
              titulo="Costo histórico"
              valor={formatearClp(consulta.data.costo)}
            />
            <TarjetaMetrica
              titulo="Margen"
              valor={formatearClp(consulta.data.margen)}
              destacada
            />
            <TarjetaMetrica
              titulo="Margen %"
              valor={formatearBps(consulta.data.margenPorcentajeBps)}
            />
          </div>

          <dl className="grid gap-3 sm:grid-cols-3">
            <DatoMeta
              titulo="Ventas consideradas"
              valor={consulta.data.ventasConsideradas}
            />
            <DatoMeta
              titulo="Unidades vendidas"
              valor={consulta.data.unidadesConsideradas}
            />
            <DatoMeta
              titulo="Líneas omitidas"
              valor={consulta.data.omitidos}
            />
          </dl>
        </div>
      ) : null}
    </section>
  );
}

function DatoMeta({ titulo, valor }: { titulo: string; valor: number }) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm">
      <dt className="text-xs font-semibold uppercase tracking-wide text-slate-500">
        {titulo}
      </dt>
      <dd className="mt-1 text-lg font-semibold text-slate-900">{valor}</dd>
    </div>
  );
}
