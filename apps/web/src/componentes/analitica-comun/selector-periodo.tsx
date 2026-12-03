import { Button } from "@base-ui/react/button";
import { useEffect, useState, type FormEvent } from "react";

import { validarPeriodo, type Periodo } from "./utilidades";

interface Props {
  valor: Periodo;
  cargando: boolean;
  alAplicar: (periodo: Periodo) => void;
}

export function SelectorPeriodo({ valor, cargando, alAplicar }: Props) {
  const [borrador, setBorrador] = useState<Periodo>(valor);
  const [error, setError] = useState<string>();

  useEffect(() => {
    setBorrador(valor);
  }, [valor]);

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    const mensaje = validarPeriodo(borrador);
    setError(mensaje);
    if (!mensaje) {
      alAplicar(borrador);
    }
  }

  return (
    <form
      onSubmit={enviar}
      className="flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm lg:flex-row lg:items-end"
    >
      <div className="flex-1">
        <label
          htmlFor="periodo-desde"
          className="mb-1 block text-sm font-medium text-slate-700"
        >
          Desde
        </label>
        <input
          id="periodo-desde"
          type="date"
          value={borrador.desde}
          onChange={(evento) =>
            setBorrador((actual) => ({ ...actual, desde: evento.target.value }))
          }
          className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm outline-none transition focus:border-sky-500 focus:ring-2 focus:ring-sky-200"
        />
      </div>

      <div className="flex-1">
        <label
          htmlFor="periodo-hasta"
          className="mb-1 block text-sm font-medium text-slate-700"
        >
          Hasta
        </label>
        <input
          id="periodo-hasta"
          type="date"
          value={borrador.hasta}
          onChange={(evento) =>
            setBorrador((actual) => ({ ...actual, hasta: evento.target.value }))
          }
          className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm outline-none transition focus:border-sky-500 focus:ring-2 focus:ring-sky-200"
        />
      </div>

      <Button
        type="submit"
        disabled={cargando}
        className="inline-flex items-center justify-center rounded-lg bg-sky-700 px-4 py-2 text-sm font-semibold text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
      >
        {cargando ? "Actualizando..." : "Aplicar período"}
      </Button>

      {error ? (
        <p role="alert" className="text-sm text-red-600 lg:max-w-xs">
          {error}
        </p>
      ) : null}
    </form>
  );
}
