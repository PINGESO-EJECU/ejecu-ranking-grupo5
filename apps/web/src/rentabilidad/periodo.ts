import type { operations } from '../api/schema'

export type Periodo = operations['obtenerRentabilidadTotal']['parameters']['query']

export function periodoInicial(modoDemo: boolean, hoy = new Date()): Periodo {
  if (modoDemo) return { desde: '2026-11-01', hasta: '2026-11-30' }
  const partes = new Intl.DateTimeFormat('en', {
    timeZone: 'America/Santiago',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(hoy)
  const valor = (tipo: 'year' | 'month' | 'day') =>
    partes.find((parte) => parte.type === tipo)?.value
  const mes = `${valor('year')}-${valor('month')}`
  return { desde: `${mes}-01`, hasta: `${mes}-${valor('day')}` }
}

export function validarPeriodo({ desde, hasta }: Periodo): string | undefined {
  if (!desde || !hasta) return 'Ingresa las dos fechas.'
  if (hasta < desde) return 'La fecha hasta debe ser igual o posterior a la fecha desde.'
}
