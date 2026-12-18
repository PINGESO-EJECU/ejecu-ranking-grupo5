package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/sesion"
)

var (
	inicioPeriodo = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	finPeriodo    = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	instanteFijo  = time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
)

type productosFalsos struct {
	productos []clientes.Producto
	err       error
}

func (p productosFalsos) Listar(context.Context) ([]clientes.Producto, error) {
	return p.productos, p.err
}

type ventasFalsas struct {
	ventas []clientes.Venta
	err    error
}

func (v ventasFalsas) ListarPeriodo(context.Context, time.Time, time.Time) ([]clientes.Venta, error) {
	return v.ventas, v.err
}

type almacenResultadosFalso struct {
	guardados []ResultadoPersistible
	err       error
}

func (a *almacenResultadosFalso) Guardar(_ context.Context, resultado ResultadoPersistible) error {
	if a.err != nil {
		return a.err
	}
	a.guardados = append(a.guardados, resultado)
	return nil
}

func productoDePrueba(id, sku string, permiteVenta bool) clientes.Producto {
	return clientes.Producto{
		ID:            id,
		SKU:           sku,
		Nombre:        "Producto " + sku,
		CostoUnitario: 9999,
		PermiteVenta:  permiteVenta,
		Activo:        true,
	}
}

func ventaDePrueba(id string, fecha time.Time, detalles ...clientes.Detalle) clientes.Venta {
	return clientes.Venta{
		ID:       id,
		Fecha:    fecha,
		Estado:   "confirmada",
		Detalles: detalles,
	}
}

func detalleDePrueba(productoID string, cantidad int32, costo, subtotal int64) clientes.Detalle {
	nombre := "Producto " + productoID
	if cantidad == 0 {
		nombre = "Línea inválida"
	}
	return clientes.Detalle{
		ProductoID:     productoID,
		Nombre:         nombre,
		Cantidad:       cantidad,
		CostoUnitario:  costo,
		PrecioUnitario: subtotal / int64(1),
		Subtotal:       subtotal,
	}
}

func servicioDePrueba(almacen AlmacenResultados, productos ProveedorProductos, ventas ProveedorVentas) *AnaliticaServicio {
	return NuevaAnalitica(almacen, productos, ventas, func() time.Time { return instanteFijo })
}

func TestCalcularRankingOrdenaPorUnidadesYLimita(t *testing.T) {
	almacen := &almacenResultadosFalso{}
	productos := productosFalsos{productos: []clientes.Producto{
		productoDePrueba("p1", "A-000001", true),
		productoDePrueba("p2", "B-000001", true),
	}}
	ventas := ventasFalsas{ventas: []clientes.Venta{
		ventaDePrueba("v1", inicioPeriodo.Add(10*time.Hour),
			detalleDePrueba("p1", 2, 100, 300),
			detalleDePrueba("p2", 5, 50, 500),
		),
		ventaDePrueba("v2", inicioPeriodo.Add(20*time.Hour),
			detalleDePrueba("p1", 10, 100, 1500),
		),
	}}
	servicio := servicioDePrueba(almacen, productos, ventas)

	resultado, err := servicio.CalcularRanking(context.Background(), inicioPeriodo, finPeriodo, 1)
	if err != nil {
		t.Fatalf("CalcularRanking devolvió error: %v", err)
	}
	if resultado.Criterio != "unidades" {
		t.Fatalf("criterio inesperado: %q", resultado.Criterio)
	}
	if resultado.VentasConsideradas != 2 || resultado.UnidadesConsideradas != 17 {
		t.Fatalf("totales inesperados: %+v", resultado)
	}
	if len(resultado.Productos) != 1 {
		t.Fatalf("se esperaba 1 producto por el límite, se obtuvieron %d", len(resultado.Productos))
	}
	if resultado.Productos[0].ProductoID != "p1" || resultado.Productos[0].Unidades != 12 || resultado.Productos[0].Posicion != 1 {
		t.Fatalf("producto inesperado: %+v", resultado.Productos[0])
	}
	if !resultado.CalculadoEn.Equal(instanteFijo) || resultado.VersionRegla != VersionRegla {
		t.Fatalf("metadatos inesperados: %+v", resultado)
	}
	if len(almacen.guardados) != 1 || almacen.guardados[0].Tipo != "ranking" {
		t.Fatalf("persistencia inesperada: %+v", almacen.guardados)
	}
	if !json.Valid(almacen.guardados[0].Payload) {
		t.Fatal("el payload persistido no es JSON válido")
	}
}

func TestCalcularMargenesUsaCostoHistoricoYConservaVentasSinProductoActual(t *testing.T) {
	almacen := &almacenResultadosFalso{}
	productos := productosFalsos{productos: []clientes.Producto{
		productoDePrueba("p1", "A-000001", true),
		productoDePrueba("p2", "B-000001", false),
	}}
	ventas := ventasFalsas{ventas: []clientes.Venta{
		ventaDePrueba("v1", inicioPeriodo.Add(10*time.Hour),
			detalleDePrueba("p1", 2, 100, 300),
			detalleDePrueba("p2", 1, 50, 100),
			detalleDePrueba("p3", 1, 50, 100),
		),
	}}
	servicio := servicioDePrueba(almacen, productos, ventas)

	resultado, err := servicio.CalcularMargenes(context.Background(), inicioPeriodo, finPeriodo, 50)
	if err != nil {
		t.Fatalf("CalcularMargenes devolvió error: %v", err)
	}
	if resultado.Totales.Ingresos != 500 || resultado.Totales.Costo != 300 || resultado.Totales.Margen != 200 {
		t.Fatalf("totales inesperados: %+v", resultado.Totales)
	}
	if resultado.Totales.MargenPorcentajeBps != 4000 {
		t.Fatalf("porcentaje inesperado: %d", resultado.Totales.MargenPorcentajeBps)
	}
	if resultado.Omitidos != 0 || resultado.UnidadesConsideradas != 4 {
		t.Fatalf("elegibilidad inesperada: %+v", resultado)
	}
	if len(resultado.Productos) != 3 {
		t.Fatalf("se esperaban 3 productos, se obtuvieron %d", len(resultado.Productos))
	}
	porID := make(map[string]MargenProducto, len(resultado.Productos))
	for _, producto := range resultado.Productos {
		porID[producto.ProductoID] = producto
	}
	if porID["p1"].Costo != 200 || porID["p1"].Margen != 100 || porID["p1"].Nombre != "Producto p1" {
		t.Fatalf("producto p1 inesperado: %+v", porID["p1"])
	}
	if porID["p2"].Nombre != "Producto p2" || porID["p2"].Costo != 50 {
		t.Fatalf("producto p2 inesperado: %+v", porID["p2"])
	}
	if porID["p3"].Nombre != "Producto p3" || porID["p3"].SKU != "" || porID["p3"].Costo != 50 {
		t.Fatalf("producto p3 inesperado: %+v", porID["p3"])
	}
	if len(almacen.guardados) != 1 || almacen.guardados[0].Tipo != "margen" || almacen.guardados[0].Margen != 200 {
		t.Fatalf("persistencia inesperada: %+v", almacen.guardados)
	}
	if almacen.guardados[0].UsuarioID != "anonimo" || almacen.guardados[0].Accion != "rentabilidad:calcular" {
		t.Fatalf("auditoría inesperada: %+v", almacen.guardados[0])
	}
}

func TestCalcularMargenesConservaIngresosCuandoFaltaElCosto(t *testing.T) {
	almacen := &almacenResultadosFalso{}
	productos := productosFalsos{productos: []clientes.Producto{
		productoDePrueba("p1", "A-000001", true),
	}}
	ventas := ventasFalsas{ventas: []clientes.Venta{
		ventaDePrueba("v1", inicioPeriodo.Add(time.Hour),
			detalleDePrueba("p1", 1, 0, 300),
		),
	}}
	servicio := servicioDePrueba(almacen, productos, ventas)

	resultado, err := servicio.CalcularMargenes(context.Background(), inicioPeriodo, finPeriodo, 0)
	if err != nil {
		t.Fatalf("CalcularMargenes devolvió error: %v", err)
	}
	if resultado.CostoConocido {
		t.Fatal("el total no debería tener costo conocido")
	}
	if len(resultado.Productos) != 1 || resultado.Productos[0].CostoConocido {
		t.Fatalf("se esperaba un producto con costo desconocido: %+v", resultado.Productos)
	}
	producto := resultado.Productos[0]
	if producto.Ingresos != 300 || producto.Unidades != 1 || producto.Costo != 0 {
		t.Fatalf("ingresos o unidades inesperados: %+v", producto)
	}
}

func TestCalcularRentabilidadRespetaElPeriodoYElEstado(t *testing.T) {
	almacen := &almacenResultadosFalso{}
	productos := productosFalsos{productos: []clientes.Producto{
		productoDePrueba("p1", "A-000001", true),
	}}
	pendiente := ventaDePrueba("pendiente", inicioPeriodo.Add(5*time.Hour), detalleDePrueba("p1", 100, 10, 1000))
	pendiente.Estado = "pendiente"
	ventas := ventasFalsas{ventas: []clientes.Venta{
		ventaDePrueba("antes", inicioPeriodo.Add(-time.Hour), detalleDePrueba("p1", 100, 10, 1000)),
		ventaDePrueba("dentro", inicioPeriodo.Add(time.Hour), detalleDePrueba("p1", 2, 100, 300)),
		ventaDePrueba("borde", finPeriodo, detalleDePrueba("p1", 100, 10, 1000)),
		pendiente,
	}}
	servicio := servicioDePrueba(almacen, productos, ventas)

	resultado, err := servicio.CalcularRentabilidad(context.Background(), inicioPeriodo, finPeriodo)
	if err != nil {
		t.Fatalf("CalcularRentabilidad devolvió error: %v", err)
	}
	if resultado.VentasConsideradas != 1 || resultado.UnidadesConsideradas != 2 {
		t.Fatalf("se debía considerar solo la venta dentro del período: %+v", resultado)
	}
	if resultado.Ingresos != 300 || resultado.Costo != 200 || resultado.Margen != 100 {
		t.Fatalf("totales inesperados: %+v", resultado)
	}
}

func TestCalcularRechazaPeriodoInvalido(t *testing.T) {
	servicio := servicioDePrueba(&almacenResultadosFalso{}, productosFalsos{}, ventasFalsas{})

	_, err := servicio.CalcularRanking(context.Background(), finPeriodo, inicioPeriodo, 10)
	if !errors.Is(err, ErrPeriodoInvalido) {
		t.Fatalf("se esperaba ErrPeriodoInvalido, se obtuvo: %v", err)
	}
}

func TestCalcularDeduplicaVentasYOmiteCantidadInvalida(t *testing.T) {
	almacen := &almacenResultadosFalso{}
	productos := productosFalsos{productos: []clientes.Producto{
		productoDePrueba("p1", "A-000001", true),
	}}
	repetida := ventaDePrueba("v1", inicioPeriodo.Add(time.Hour),
		detalleDePrueba("p1", 2, 100, 300),
	)
	invalida := ventaDePrueba("v2", inicioPeriodo.Add(2*time.Hour),
		detalleDePrueba("p1", 0, 100, 0),
		detalleDePrueba("p1", 1, 100, 150),
	)
	ventas := ventasFalsas{ventas: []clientes.Venta{repetida, repetida, invalida}}
	servicio := servicioDePrueba(almacen, productos, ventas)

	resultado, err := servicio.CalcularRanking(context.Background(), inicioPeriodo, finPeriodo, 10)
	if err != nil {
		t.Fatalf("CalcularRanking devolvió error: %v", err)
	}
	if resultado.VentasConsideradas != 2 || resultado.UnidadesConsideradas != 3 || resultado.Omitidos != 1 {
		t.Fatalf("conteos inesperados: %+v", resultado)
	}
	if len(resultado.Productos) != 1 || resultado.Productos[0].Unidades != 3 {
		t.Fatalf("productos inesperados: %+v", resultado.Productos)
	}
}

func TestCalcularPropagaProveedorCaido(t *testing.T) {
	casos := map[string]*AnaliticaServicio{
		"productos": servicioDePrueba(&almacenResultadosFalso{}, productosFalsos{err: errors.New("caído")}, ventasFalsas{}),
		"ventas":    servicioDePrueba(&almacenResultadosFalso{}, productosFalsos{}, ventasFalsas{err: errors.New("caído")}),
	}

	for nombre, servicio := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := servicio.CalcularRentabilidad(context.Background(), inicioPeriodo, finPeriodo)
			if !errors.Is(err, ErrProveedor) {
				t.Fatalf("se esperaba ErrProveedor, se obtuvo: %v", err)
			}
		})
	}
}

func TestCalcularRegistraSolicitanteEnAuditoria(t *testing.T) {
	almacen := &almacenResultadosFalso{}
	productos := productosFalsos{productos: []clientes.Producto{
		productoDePrueba("p1", "A-000001", true),
	}}
	servicio := servicioDePrueba(almacen, productos, ventasFalsas{})
	ctx := sesion.Con(context.Background(), sesion.Datos{
		UsuarioID: "11111111-1111-4111-8111-111111111111",
		RequestID: "req-auditoria",
	})

	if _, err := servicio.CalcularRanking(ctx, inicioPeriodo, finPeriodo, 10); err != nil {
		t.Fatalf("CalcularRanking devolvió error: %v", err)
	}
	if len(almacen.guardados) != 1 {
		t.Fatalf("se esperaba un guardado, se obtuvieron %d", len(almacen.guardados))
	}
	guardado := almacen.guardados[0]
	if guardado.UsuarioID != "11111111-1111-4111-8111-111111111111" ||
		guardado.RequestID != "req-auditoria" ||
		guardado.Accion != "ranking:calcular" ||
		guardado.Recurso != "/api/v1/rankings/productos" {
		t.Fatalf("auditoría inesperada: %+v", guardado)
	}
}

func TestCalcularFallaSiNoPuedePersistir(t *testing.T) {
	almacen := &almacenResultadosFalso{err: errors.New("sin conexión")}
	servicio := servicioDePrueba(almacen, productosFalsos{}, ventasFalsas{})

	_, err := servicio.CalcularRentabilidad(context.Background(), inicioPeriodo, finPeriodo)
	if !errors.Is(err, ErrPersistencia) {
		t.Fatalf("se esperaba ErrPersistencia, se obtuvo: %v", err)
	}
}

func TestCalcularDetectaDesbordamiento(t *testing.T) {
	servicio := servicioDePrueba(
		&almacenResultadosFalso{},
		productosFalsos{productos: []clientes.Producto{productoDePrueba("p1", "A-000001", true)}},
		ventasFalsas{ventas: []clientes.Venta{
			ventaDePrueba("v1", inicioPeriodo.Add(time.Hour),
				detalleDePrueba("p1", 1, 1, math.MaxInt64),
				detalleDePrueba("p1", 1, 1, 1),
			),
		}},
	)

	_, err := servicio.CalcularRentabilidad(context.Background(), inicioPeriodo, finPeriodo)
	if !errors.Is(err, ErrDesbordamiento) {
		t.Fatalf("se esperaba ErrDesbordamiento, se obtuvo: %v", err)
	}
}
