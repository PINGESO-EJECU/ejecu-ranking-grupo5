import { useState } from "react";

import type { RangoAnalitica } from "../../api/analitica";
import {
  aRangoRfc3339,
  formatearFechaCorta,
  periodoInicial,
  SelectorPeriodo,
  type Periodo,
} from "../../componentes/analitica-comun";
import { Margenes } from "../../componentes/margenes";
import { Ranking } from "../../componentes/ranking";
import { Rentabilidad } from "../../componentes/rentabilidad";

export function Inicio() {
  const [periodo, setPeriodo] = useState<Periodo>(() => periodoInicial());
  const [rango, setRango] = useState<RangoAnalitica>(() =>
    aRangoRfc3339(periodo),
  );

  function aplicarPeriodo(nuevo: Periodo) {
    setPeriodo(nuevo);
    setRango(aRangoRfc3339(nuevo));
  }

  return (
    <main className="mx-auto flex min-h-screen w-full max-w-6xl flex-col gap-6 px-4 py-10 sm:px-6">
      <header className="rounded-2xl bg-slate-900 px-6 py-8 text-white shadow-lg">
        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-sky-300">
          PINGESO · Grupo 5
        </p>
        <h1 className="mt-3 text-3xl font-bold sm:text-4xl">
          Ranking y rentabilidad
        </h1>
        <p className="mt-3 max-w-2xl text-sm text-slate-300 sm:text-base">
          Analiza los productos más vendidos, el margen por producto y la
          rentabilidad del período a partir de las ventas confirmadas y del costo
          histórico registrado en cada línea.
        </p>
      </header>

      <div className="flex flex-col gap-2">
        <SelectorPeriodo
          valor={periodo}
          cargando={false}
          alAplicar={aplicarPeriodo}
        />
        <p className="px-1 text-xs text-slate-500">
          Período aplicado: {formatearFechaCorta(`${periodo.desde}T00:00:00.000Z`)}{" "}
          al {formatearFechaCorta(`${periodo.hasta}T00:00:00.000Z`)}
        </p>
      </div>

      <Rentabilidad rango={rango} />
      <Ranking rango={rango} />
      <Margenes rango={rango} />

      <footer className="mt-auto border-t border-slate-200 pt-4 text-xs text-slate-500">
        Los importes se expresan en pesos chilenos (CLP) y el margen porcentual en
        basis points calculados sobre los ingresos.
      </footer>
    </main>
  );
}
