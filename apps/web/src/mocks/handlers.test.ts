import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { handlers } from "./handlers";

const servidor = setupServer(...handlers);

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

describe("handlers MSW", () => {
  it("lista los ejemplos iniciales", async () => {
    const respuesta = await fetch("http://localhost/api/v1/ejemplos");
    expect(respuesta.status).toBe(200);

    const cuerpo = (await respuesta.json()) as { ejemplos: unknown[] };
    expect(cuerpo.ejemplos.length).toBeGreaterThanOrEqual(2);
  });

  it("crea un ejemplo y lo devuelve", async () => {
    const respuesta = await fetch("http://localhost/api/v1/ejemplos", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ nombre: "Ejemplo mock", descripcion: "Desde MSW." }),
    });
    expect(respuesta.status).toBe(201);

    const cuerpo = (await respuesta.json()) as { nombre: string; id: string };
    expect(cuerpo.nombre).toBe("Ejemplo mock");
    expect(cuerpo.id).not.toBe("");
  });

  it("rechaza un nombre en blanco", async () => {
    const respuesta = await fetch("http://localhost/api/v1/ejemplos", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ nombre: "   " }),
    });
    expect(respuesta.status).toBe(400);
  });

  it("devuelve el ranking respetando el límite", async () => {
    const respuesta = await fetch(
      "http://localhost/api/v1/rankings/productos?desde=2026-12-01T00:00:00Z&hasta=2027-01-01T00:00:00Z&limite=1",
    );
    expect(respuesta.status).toBe(200);

    const cuerpo = (await respuesta.json()) as {
      desde: string;
      productos: { productoId: string }[];
    };
    expect(cuerpo.desde).toBe("2026-12-01T00:00:00Z");
    expect(cuerpo.productos).toHaveLength(1);
    expect(cuerpo.productos[0].productoId).toBe("p1");
  });

  it("rechaza un período incompleto o invertido", async () => {
    const incompleto = await fetch(
      "http://localhost/api/v1/rankings/productos?desde=2026-12-01T00:00:00Z",
    );
    expect(incompleto.status).toBe(422);

    const invertido = await fetch(
      "http://localhost/api/v1/margenes/productos?desde=2027-01-01T00:00:00Z&hasta=2026-12-01T00:00:00Z",
    );
    expect(invertido.status).toBe(422);
  });

  it("devuelve la rentabilidad del período", async () => {
    const respuesta = await fetch(
      "http://localhost/api/v1/rentabilidades?desde=2026-12-01T00:00:00Z&hasta=2027-01-01T00:00:00Z",
    );
    expect(respuesta.status).toBe(200);

    const cuerpo = (await respuesta.json()) as {
      ingresos: number;
      costo: number;
      margen: number;
      margenPorcentajeBps: number;
    };
    expect(cuerpo.ingresos).toBe(6300);
    expect(cuerpo.costo).toBe(4200);
    expect(cuerpo.margen).toBe(2100);
    expect(cuerpo.margenPorcentajeBps).toBe(3333);
  });
});
