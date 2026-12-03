import { cliente } from "./cliente";
import { mensajeDeError } from "./errores";
import type { components } from "./esquema";

export type Ranking = components["schemas"]["Ranking"];
export type Margenes = components["schemas"]["Margenes"];
export type Rentabilidad = components["schemas"]["Rentabilidad"];

export interface RangoAnalitica {
  desde: string;
  hasta: string;
}

export async function obtenerRanking(
  rango: RangoAnalitica & { limite: number },
): Promise<Ranking> {
  const { data, error, response } = await cliente.GET(
    "/api/v1/rankings/productos",
    {
      params: {
        query: {
          desde: rango.desde,
          hasta: rango.hasta,
          limite: rango.limite,
        },
      },
    },
  );
  if (error || !data) {
    throw new Error(mensajeDeError(error, response.status));
  }
  return data;
}

export async function obtenerMargenes(
  rango: RangoAnalitica & { limite: number },
): Promise<Margenes> {
  const { data, error, response } = await cliente.GET(
    "/api/v1/margenes/productos",
    {
      params: {
        query: {
          desde: rango.desde,
          hasta: rango.hasta,
          limite: rango.limite,
        },
      },
    },
  );
  if (error || !data) {
    throw new Error(mensajeDeError(error, response.status));
  }
  return data;
}

export async function obtenerRentabilidad(
  rango: RangoAnalitica,
): Promise<Rentabilidad> {
  const { data, error, response } = await cliente.GET(
    "/api/v1/rentabilidades",
    {
      params: { query: { desde: rango.desde, hasta: rango.hasta } },
    },
  );
  if (error || !data) {
    throw new Error(mensajeDeError(error, response.status));
  }
  return data;
}
