interface Props {
  titulo: string;
  valor: string;
  detalle?: string;
  destacada?: boolean;
}

export function TarjetaMetrica({ titulo, valor, detalle, destacada }: Props) {
  return (
    <div
      className={
        destacada
          ? "rounded-xl border border-sky-200 bg-sky-50 px-4 py-3 shadow-sm"
          : "rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm"
      }
    >
      <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">
        {titulo}
      </p>
      <p className="mt-1 text-xl font-semibold text-slate-900">{valor}</p>
      {detalle ? <p className="mt-1 text-xs text-slate-500">{detalle}</p> : null}
    </div>
  );
}
