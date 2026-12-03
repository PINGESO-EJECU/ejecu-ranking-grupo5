import { cliente } from "./cliente";
import { mensajeDeError } from "./errores";
import type { components } from "./esquema";

export type Ejemplo = components["schemas"]["Ejemplo"];
export type CrearEjemplo = components["schemas"]["CrearEjemplo"];

export async function listarEjemplos(): Promise<Ejemplo[]> {
  const { data, error, response } = await cliente.GET("/api/v1/ejemplos");
  if (error) {
    throw new Error(mensajeDeError(error, response.status));
  }
  return data?.ejemplos ?? [];
}

export async function crearEjemplo(entrada: CrearEjemplo): Promise<Ejemplo> {
  const { data, error, response } = await cliente.POST("/api/v1/ejemplos", {
    body: entrada,
  });
  if (error || !data) {
    throw new Error(mensajeDeError(error, response.status));
  }
  return data;
}
