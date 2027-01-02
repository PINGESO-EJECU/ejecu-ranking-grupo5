import assert from 'node:assert/strict'

function requerido(nombre) {
  const valor = process.env[nombre]
  if (!valor) throw new Error('Falta ' + nombre)
  return valor
}

const sesion = requerido('HITO3_SESION')
const desde = new Date(requerido('HITO3_DESDE')).toISOString()
const hasta = new Date(requerido('HITO3_HASTA')).toISOString()
assert.ok(desde < hasta, 'El intervalo de prueba debe ser creciente')

async function consultar(base, ruta, parametros) {
  const url = new URL(ruta, base)
  url.search = new URLSearchParams(parametros).toString()
  const respuesta = await fetch(url, {
    headers: { Accept: 'application/json', Cookie: 'sesion=' + sesion },
    signal: AbortSignal.timeout(10000),
    redirect: 'error',
  })
  assert.equal(respuesta.status, 200, url.pathname + ' mediante Prism')
  return respuesta.json()
}

const g3 = requerido('HITO3_G3_PROXY_URL')
const g9 = requerido('HITO3_G9_PROXY_URL')
const productos = await consultar(g3, '/api/productos')
assert.ok(Array.isArray(productos.productos), 'G3 debe devolver un listado')
const ventas = await consultar(g9, '/api/ventas', {
  desde,
  hasta,
  pagina: '1',
  tamano: '100',
})
assert.equal(ventas.pagina, 1)
assert.ok(Array.isArray(ventas.items), 'G9 debe devolver ventas en items')
const venta = ventas.items.find(
  ({ estado }) => estado === 'emitida' || estado === 'confirmada',
)
assert.ok(venta?.id, 'Sembrar una venta confirmada en la primera página del intervalo')
const detalle = await consultar(g9, '/api/ventas/' + encodeURIComponent(venta.id))
assert.equal(detalle.id, venta.id)
assert.ok(detalle.detalles?.length, 'La venta de prueba debe tener líneas')
for (const linea of detalle.detalles) {
  assert.ok(
    Number.isInteger(linea.costo_unitario),
    'Cada línea debe incluir costo histórico',
  )
}
console.log(
  'Contratos G3 y G9: listado de productos, página de ventas y detalle con costo verificados',
)
