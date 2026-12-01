export const enteroCL = new Intl.NumberFormat('es-CL')
const moneda = new Intl.NumberFormat('es-CL', {
  style: 'currency',
  currency: 'CLP',
  maximumFractionDigits: 0,
})
const porcentaje = new Intl.NumberFormat('es-CL', {
  style: 'percent',
  maximumFractionDigits: 2,
})

export const pesosCL = (valor: number | null) =>
  valor === null ? 'Sin costo disponible' : moneda.format(valor)
export const porcentajeCL = (valor: number | null | undefined) =>
  valor == null ? 'No calculable' : porcentaje.format(valor / 100)
export const fechaCL = (fecha: string) => fecha.split('-').reverse().join('-')
