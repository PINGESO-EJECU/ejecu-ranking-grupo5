import { describe, expect, it } from "vitest";

import {
  aRangoRfc3339,
  formatearBps,
  formatearClp,
  periodoInicial,
  validarPeriodo,
} from "./utilidades";

describe("utilidades de analítica", () => {
  it("calcula el período inicial del mes", () => {
    expect(periodoInicial(new Date("2026-12-03T10:00:00Z"))).toEqual({
      desde: "2026-12-01",
      hasta: "2026-12-03",
    });
  });

  it("convierte el período a un rango RFC 3339 con extremo superior exclusivo", () => {
    expect(
      aRangoRfc3339({ desde: "2026-12-01", hasta: "2026-12-31" }),
    ).toEqual({
      desde: "2026-12-01T00:00:00.000Z",
      hasta: "2027-01-01T00:00:00.000Z",
    });
  });

  it("valida el orden del período", () => {
    expect(
      validarPeriodo({ desde: "2026-12-01", hasta: "2026-12-10" }),
    ).toBeUndefined();
    expect(
      validarPeriodo({ desde: "2026-12-10", hasta: "2026-12-01" }),
    ).toBe("La fecha de inicio no puede ser posterior a la de término.");
  });

  it("formatea montos CLP sin decimales", () => {
    const formateado = formatearClp(1260);
    expect(formateado).toContain("1.260");
    expect(formateado).not.toContain(",");
  });

  it("formatea basis points como porcentaje", () => {
    expect(formatearBps(3174)).toBe("31,74%");
    expect(formatearBps(-500)).toBe("-5,00%");
  });
});
