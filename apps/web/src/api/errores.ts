import type { components } from "./esquema";

export function mensajeDeError(error: unknown, estado: number): string {
  if (esProblema(error)) {
    return error.detail ?? error.title;
  }
  return `La API respondió con estado ${estado}.`;
}

export function esProblema(
  valor: unknown,
): valor is components["schemas"]["Problema"] {
  return typeof valor === "object" && valor !== null && "title" in valor;
}
