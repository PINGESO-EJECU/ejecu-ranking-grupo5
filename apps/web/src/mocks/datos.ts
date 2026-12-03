import type { Ejemplo } from "../api/ejemplos";
import type { Margenes, Ranking, Rentabilidad } from "../api/analitica";

export const ejemplosIniciales: Ejemplo[] = [
  {
    id: "11111111-1111-4111-8111-111111111111",
    nombre: "Primer ejemplo",
    descripcion: "Fila de demostración servida por MSW.",
    creadoEn: "2026-01-01T12:00:00Z",
  },
  {
    id: "22222222-2222-4222-8222-222222222222",
    nombre: "Segundo ejemplo",
    descripcion: "Otra fila para probar el listado sin backend.",
    creadoEn: "2026-01-02T12:00:00Z",
  },
];

export const rankingInicial: Ranking = {
  desde: "",
  hasta: "",
  criterio: "unidades",
  calculadoEn: "2026-12-15T12:00:00Z",
  versionRegla: 1,
  ventasConsideradas: 8,
  unidadesConsideradas: 42,
  omitidos: 2,
  productos: [
    {
      posicion: 1,
      productoId: "p1",
      sku: "BEB-000001",
      nombre: "Café molido 1 kg",
      unidades: 30,
      ingresos: 4500,
      lineas: 5,
    },
    {
      posicion: 2,
      productoId: "p2",
      sku: "BEB-000002",
      nombre: "Té verde 500 g",
      unidades: 12,
      ingresos: 1800,
      lineas: 3,
    },
  ],
};

export const margenesInicial: Margenes = {
  desde: "",
  hasta: "",
  calculadoEn: "2026-12-15T12:00:00Z",
  versionRegla: 1,
  ventasConsideradas: 8,
  unidadesConsideradas: 42,
  omitidos: 2,
  totales: {
    ingresos: 6300,
    costo: 4200,
    margen: 2100,
    margenPorcentajeBps: 3333,
  },
  productos: [
    {
      posicion: 1,
      productoId: "p1",
      sku: "BEB-000001",
      nombre: "Café molido 1 kg",
      unidades: 30,
      ingresos: 4500,
      costo: 3000,
      margen: 1500,
      margenPorcentajeBps: 3333,
      lineas: 5,
    },
    {
      posicion: 2,
      productoId: "p2",
      sku: "BEB-000002",
      nombre: "Té verde 500 g",
      unidades: 12,
      ingresos: 1800,
      costo: 1200,
      margen: 600,
      margenPorcentajeBps: 3333,
      lineas: 3,
    },
  ],
};

export const rentabilidadInicial: Rentabilidad = {
  desde: "",
  hasta: "",
  calculadoEn: "2026-12-15T12:00:00Z",
  versionRegla: 1,
  ventasConsideradas: 8,
  unidadesConsideradas: 42,
  omitidos: 2,
  ingresos: 6300,
  costo: 4200,
  margen: 2100,
  margenPorcentajeBps: 3333,
};
