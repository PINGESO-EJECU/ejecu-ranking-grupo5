export interface Periodo {
  desde: string;
  hasta: string;
}

const formateadorClp = new Intl.NumberFormat("es-CL", {
  style: "currency",
  currency: "CLP",
  maximumFractionDigits: 0,
});

const formateadorFecha = new Intl.DateTimeFormat("es-CL", {
  dateStyle: "medium",
  timeZone: "UTC",
});

const formateadorFechaHora = new Intl.DateTimeFormat("es-CL", {
  dateStyle: "medium",
  timeStyle: "short",
  timeZone: "America/Santiago",
});

export function periodoInicial(ahora: Date = new Date()): Periodo {
  const anio = ahora.getUTCFullYear();
  const mes = ahora.getUTCMonth();
  const dia = ahora.getUTCDate();
  return {
    desde: aFechaISO(new Date(Date.UTC(anio, mes, 1))),
    hasta: aFechaISO(new Date(Date.UTC(anio, mes, dia))),
  };
}

export function validarPeriodo(periodo: Periodo): string | undefined {
  const desde = parsearFecha(periodo.desde);
  const hasta = parsearFecha(periodo.hasta);
  if (!desde || !hasta) {
    return "Selecciona una fecha de inicio y una de término válidas.";
  }
  if (desde.getTime() > hasta.getTime()) {
    return "La fecha de inicio no puede ser posterior a la de término.";
  }
  return undefined;
}

export function aRangoRfc3339(periodo: Periodo): { desde: string; hasta: string } {
  const desde = parsearFecha(periodo.desde);
  const hasta = parsearFecha(periodo.hasta);
  if (!desde || !hasta) {
    throw new Error("El período contiene fechas inválidas.");
  }
  const limite = new Date(hasta.getTime());
  limite.setUTCDate(limite.getUTCDate() + 1);
  return { desde: desde.toISOString(), hasta: limite.toISOString() };
}

export function formatearClp(valor: number): string {
  return formateadorClp.format(valor);
}

export function formatearBps(bps: number): string {
  return `${(bps / 100).toFixed(2).replace(".", ",")}%`;
}

export function formatearFechaCorta(valor: string): string {
  const fecha = new Date(valor);
  if (Number.isNaN(fecha.getTime())) {
    return "Fecha inválida";
  }
  return formateadorFecha.format(fecha);
}

export function formatearFechaHora(valor: string): string {
  const fecha = new Date(valor);
  if (Number.isNaN(fecha.getTime())) {
    return "Fecha inválida";
  }
  return formateadorFechaHora.format(fecha);
}

function aFechaISO(fecha: Date): string {
  return fecha.toISOString().slice(0, 10);
}

function parsearFecha(valor: string): Date | undefined {
  if (!valor) {
    return undefined;
  }
  const fecha = new Date(`${valor}T00:00:00.000Z`);
  return Number.isNaN(fecha.getTime()) ? undefined : fecha;
}
