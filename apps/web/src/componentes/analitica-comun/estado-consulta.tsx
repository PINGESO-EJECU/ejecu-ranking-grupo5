import { Button } from "@base-ui/react/button";

interface PropsError {
  mensaje: string;
  alReintentar: () => void;
  reintentando: boolean;
}

export function EstadoCargando({ mensaje }: { mensaje: string }) {
  return (
    <p className="rounded-lg border border-slate-200 bg-white px-4 py-6 text-center text-sm text-slate-500">
      {mensaje}
    </p>
  );
}

export function EstadoError({ mensaje, alReintentar, reintentando }: PropsError) {
  return (
    <div
      role="alert"
      className="flex flex-col gap-3 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 sm:flex-row sm:items-center sm:justify-between"
    >
      <span>{mensaje}</span>
      <Button
        type="button"
        onClick={alReintentar}
        disabled={reintentando}
        className="self-start rounded-lg border border-red-300 bg-white px-3 py-1.5 text-sm font-medium text-red-700 transition hover:bg-red-100 disabled:cursor-not-allowed disabled:opacity-60"
      >
        {reintentando ? "Reintentando..." : "Reintentar"}
      </Button>
    </div>
  );
}

export function EstadoVacio({ mensaje }: { mensaje: string }) {
  return (
    <p className="rounded-lg border border-dashed border-slate-300 px-4 py-6 text-center text-sm text-slate-500">
      {mensaje}
    </p>
  );
}
