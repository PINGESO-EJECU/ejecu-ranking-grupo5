import { delay, http, HttpResponse } from "msw";

import type { CrearEjemplo, Ejemplo } from "../api/ejemplos";
import {
  ejemplosIniciales,
  margenesInicial,
  rankingInicial,
  rentabilidadInicial,
} from "./datos";

let ejemplos: Ejemplo[] = [...ejemplosIniciales];

const origen = typeof window === "undefined" ? "http://localhost" : window.location.origin;
const rutaEjemplos = `${origen}/api/v1/ejemplos`;
const rutaRanking = `${origen}/api/v1/rankings/productos`;
const rutaMargenes = `${origen}/api/v1/margenes/productos`;
const rutaRentabilidad = `${origen}/api/v1/rentabilidades`;

function problema(estado: number, titulo: string, detalle: string) {
  return HttpResponse.json(
    {
      type: "about:blank",
      title: titulo,
      status: estado,
      detail: detalle,
    },
    {
      status: estado,
      headers: { "Content-Type": "application/problem+json" },
    },
  );
}

function leerRango(request: Request):
  | { desde: string; hasta: string; limite: number }
  | { error: ReturnType<typeof problema> } {
  const url = new URL(request.url);
  const desde = url.searchParams.get("desde");
  const hasta = url.searchParams.get("hasta");
  if (!desde || !hasta) {
    return {
      error: problema(
        422,
        "Período inválido",
        "Debes indicar las fechas de inicio y término.",
      ),
    };
  }
  const inicio = new Date(desde);
  const termino = new Date(hasta);
  if (Number.isNaN(inicio.getTime()) || Number.isNaN(termino.getTime())) {
    return {
      error: problema(422, "Período inválido", "Las fechas no son válidas."),
    };
  }
  if (inicio.getTime() >= termino.getTime()) {
    return {
      error: problema(
        422,
        "Período inválido",
        "La fecha de inicio debe ser anterior a la de término.",
      ),
    };
  }
  const limiteLeido = Number(url.searchParams.get("limite") ?? "10");
  const limite = Number.isFinite(limiteLeido)
    ? Math.min(Math.max(Math.trunc(limiteLeido), 1), 100)
    : 10;
  return { desde, hasta, limite };
}

export const handlers = [
  http.get(rutaEjemplos, async () => {
    await delay(250);
    return HttpResponse.json({ ejemplos });
  }),

  http.post(rutaEjemplos, async ({ request }) => {
    const entrada = (await request.json()) as CrearEjemplo;
    const nombre = (entrada.nombre ?? "").trim();

    if (!nombre) {
      return problema(400, "Solicitud inválida", "El nombre es obligatorio.");
    }

    const nuevo: Ejemplo = {
      id: crypto.randomUUID(),
      nombre,
      descripcion: (entrada.descripcion ?? "").trim(),
      creadoEn: new Date().toISOString(),
    };
    ejemplos = [...ejemplos, nuevo];

    await delay(200);
    return HttpResponse.json(nuevo, { status: 201 });
  }),

  http.get(rutaRanking, async ({ request }) => {
    await delay(250);
    const rango = leerRango(request);
    if ("error" in rango) {
      return rango.error;
    }
    return HttpResponse.json({
      ...rankingInicial,
      desde: rango.desde,
      hasta: rango.hasta,
      productos: rankingInicial.productos.slice(0, rango.limite),
    });
  }),

  http.get(rutaMargenes, async ({ request }) => {
    await delay(250);
    const rango = leerRango(request);
    if ("error" in rango) {
      return rango.error;
    }
    return HttpResponse.json({
      ...margenesInicial,
      desde: rango.desde,
      hasta: rango.hasta,
      productos: margenesInicial.productos.slice(0, rango.limite),
    });
  }),

  http.get(rutaRentabilidad, async ({ request }) => {
    await delay(250);
    const rango = leerRango(request);
    if ("error" in rango) {
      return rango.error;
    }
    return HttpResponse.json({
      ...rentabilidadInicial,
      desde: rango.desde,
      hasta: rango.hasta,
    });
  }),
];
