package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes"
)

// VersionRegla identifica la versión de las reglas de cálculo. Se incrementa
// cuando cambia la fórmula, la elegibilidad o el significado de los montos.
const VersionRegla = 1

var (
	ErrPeriodoInvalido = errors.New("el período es inválido")
	ErrProveedor       = errors.New("un proveedor de datos no está disponible")
	ErrDesbordamiento  = errors.New("desbordamiento al calcular los montos")
	ErrPersistencia    = errors.New("no se pudo registrar el resultado")
)

type ProveedorProductos interface {
	Listar(ctx context.Context) ([]clientes.Producto, error)
}

type ProveedorVentas interface {
	ListarPeriodo(ctx context.Context, desde, hasta time.Time) ([]clientes.Venta, error)
}

type AlmacenResultados interface {
	Guardar(ctx context.Context, resultado ResultadoPersistible) error
}

type ResultadoPersistible struct {
	Tipo                 string
	Desde                time.Time
	Hasta                time.Time
	CalculadoEn          time.Time
	VersionRegla         int
	Parametros           []byte
	VentasConsideradas   int64
	UnidadesConsideradas int64
	Ingresos             int64
	Costo                int64
	Margen               int64
	Payload              []byte
	UsuarioID            string
	Accion               string
	Recurso              string
	RequestID            string
}

type AnaliticaServicio struct {
	almacen   AlmacenResultados
	productos ProveedorProductos
	ventas    ProveedorVentas
	reloj     func() time.Time
}

func NuevaAnalitica(
	almacen AlmacenResultados,
	productos ProveedorProductos,
	ventas ProveedorVentas,
	reloj func() time.Time,
) *AnaliticaServicio {
	if reloj == nil {
		reloj = time.Now
	}
	return &AnaliticaServicio{
		almacen:   almacen,
		productos: productos,
		ventas:    ventas,
		reloj:     reloj,
	}
}

type Ranking struct {
	Desde                time.Time         `json:"desde"`
	Hasta                time.Time         `json:"hasta"`
	Criterio             string            `json:"criterio"`
	CalculadoEn          time.Time         `json:"calculadoEn"`
	VersionRegla         int               `json:"versionRegla"`
	VentasConsideradas   int64             `json:"ventasConsideradas"`
	UnidadesConsideradas int64             `json:"unidadesConsideradas"`
	Omitidos             int64             `json:"omitidos"`
	Productos            []RankingProducto `json:"productos"`
}

type RankingProducto struct {
	Posicion   int    `json:"posicion"`
	ProductoID string `json:"productoId"`
	SKU        string `json:"sku"`
	Nombre     string `json:"nombre"`
	Unidades   int64  `json:"unidades"`
	Ingresos   int64  `json:"ingresos"`
	Lineas     int64  `json:"lineas"`
}

type Margenes struct {
	Desde                time.Time        `json:"desde"`
	Hasta                time.Time        `json:"hasta"`
	CalculadoEn          time.Time        `json:"calculadoEn"`
	VersionRegla         int              `json:"versionRegla"`
	VentasConsideradas   int64            `json:"ventasConsideradas"`
	UnidadesConsideradas int64            `json:"unidadesConsideradas"`
	Omitidos             int64            `json:"omitidos"`
	CostoConocido        bool             `json:"costoConocido"`
	Totales              TotalesMargen    `json:"totales"`
	Productos            []MargenProducto `json:"productos"`
}

type TotalesMargen struct {
	Ingresos            int64 `json:"ingresos"`
	Costo               int64 `json:"costo"`
	Margen              int64 `json:"margen"`
	MargenPorcentajeBps int64 `json:"margenPorcentajeBps"`
}

type MargenProducto struct {
	Posicion            int    `json:"posicion"`
	ProductoID          string `json:"productoId"`
	SKU                 string `json:"sku"`
	Nombre              string `json:"nombre"`
	Unidades            int64  `json:"unidades"`
	Ingresos            int64  `json:"ingresos"`
	Costo               int64  `json:"costo"`
	CostoConocido       bool   `json:"costoConocido"`
	Margen              int64  `json:"margen"`
	MargenPorcentajeBps int64  `json:"margenPorcentajeBps"`
	Lineas              int64  `json:"lineas"`
}

type Rentabilidad struct {
	Desde                time.Time `json:"desde"`
	Hasta                time.Time `json:"hasta"`
	CalculadoEn          time.Time `json:"calculadoEn"`
	VersionRegla         int       `json:"versionRegla"`
	VentasConsideradas   int64     `json:"ventasConsideradas"`
	UnidadesConsideradas int64     `json:"unidadesConsideradas"`
	Omitidos             int64     `json:"omitidos"`
	CostoConocido        bool      `json:"costoConocido"`
	Ingresos             int64     `json:"ingresos"`
	Costo                int64     `json:"costo"`
	Margen               int64     `json:"margen"`
	MargenPorcentajeBps  int64     `json:"margenPorcentajeBps"`
}

type acumulado struct {
	producto      clientes.Producto
	unidades      int64
	ingresos      int64
	costo         int64
	costoConocido bool
	lineas        int64
}

type agregado struct {
	ventasConsideradas   int64
	unidadesConsideradas int64
	omitidos             int64
	ingresos             int64
	costo                int64
	costoConocido        bool
	porProducto          map[string]*acumulado
}

func (s *AnaliticaServicio) CalcularRanking(ctx context.Context, desde, hasta time.Time, limite int) (Ranking, error) {
	if err := validarPeriodo(desde, hasta); err != nil {
		return Ranking{}, err
	}
	datos, err := s.agregar(ctx, desde, hasta)
	if err != nil {
		return Ranking{}, err
	}

	items := make([]RankingProducto, 0, len(datos.porProducto))
	for _, acumuladoProducto := range datos.porProducto {
		items = append(items, RankingProducto{
			ProductoID: acumuladoProducto.producto.ID,
			SKU:        acumuladoProducto.producto.SKU,
			Nombre:     acumuladoProducto.producto.Nombre,
			Unidades:   acumuladoProducto.unidades,
			Ingresos:   acumuladoProducto.ingresos,
			Lineas:     acumuladoProducto.lineas,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Unidades != items[j].Unidades {
			return items[i].Unidades > items[j].Unidades
		}
		if items[i].Ingresos != items[j].Ingresos {
			return items[i].Ingresos > items[j].Ingresos
		}
		if items[i].SKU != items[j].SKU {
			return items[i].SKU < items[j].SKU
		}
		return items[i].ProductoID < items[j].ProductoID
	})
	items = aplicarLimite(items, limite)
	for i := range items {
		items[i].Posicion = i + 1
	}

	calculadoEn := s.reloj().UTC()
	resultado := Ranking{
		Desde:                desde,
		Hasta:                hasta,
		Criterio:             "unidades",
		CalculadoEn:          calculadoEn,
		VersionRegla:         VersionRegla,
		VentasConsideradas:   datos.ventasConsideradas,
		UnidadesConsideradas: datos.unidadesConsideradas,
		Omitidos:             datos.omitidos,
		Productos:            items,
	}
	if err := s.persistir(ctx, "ranking", desde, hasta, calculadoEn, map[string]any{
		"limite":   limite,
		"criterio": "unidades",
	}, datos, resultado); err != nil {
		return Ranking{}, err
	}
	return resultado, nil
}

func (s *AnaliticaServicio) CalcularMargenes(ctx context.Context, desde, hasta time.Time, limite int) (Margenes, error) {
	if err := validarPeriodo(desde, hasta); err != nil {
		return Margenes{}, err
	}
	datos, err := s.agregar(ctx, desde, hasta)
	if err != nil {
		return Margenes{}, err
	}

	items := make([]MargenProducto, 0, len(datos.porProducto))
	for _, acumuladoProducto := range datos.porProducto {
		margen, err := restar(acumuladoProducto.ingresos, acumuladoProducto.costo)
		if err != nil {
			return Margenes{}, err
		}
		porcentaje, err := porcentajeBps(margen, acumuladoProducto.ingresos)
		if err != nil {
			return Margenes{}, err
		}
		items = append(items, MargenProducto{
			ProductoID:          acumuladoProducto.producto.ID,
			SKU:                 acumuladoProducto.producto.SKU,
			Nombre:              acumuladoProducto.producto.Nombre,
			Unidades:            acumuladoProducto.unidades,
			Ingresos:            acumuladoProducto.ingresos,
			Costo:               acumuladoProducto.costo,
			CostoConocido:       acumuladoProducto.costoConocido,
			Margen:              margen,
			MargenPorcentajeBps: porcentaje,
			Lineas:              acumuladoProducto.lineas,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CostoConocido != items[j].CostoConocido {
			return items[i].CostoConocido
		}
		if items[i].Margen != items[j].Margen {
			return items[i].Margen > items[j].Margen
		}
		if items[i].Unidades != items[j].Unidades {
			return items[i].Unidades > items[j].Unidades
		}
		if items[i].SKU != items[j].SKU {
			return items[i].SKU < items[j].SKU
		}
		return items[i].ProductoID < items[j].ProductoID
	})
	items = aplicarLimite(items, limite)
	for i := range items {
		items[i].Posicion = i + 1
	}

	margenTotal, err := restar(datos.ingresos, datos.costo)
	if err != nil {
		return Margenes{}, err
	}
	porcentajeTotal, err := porcentajeBps(margenTotal, datos.ingresos)
	if err != nil {
		return Margenes{}, err
	}

	calculadoEn := s.reloj().UTC()
	resultado := Margenes{
		Desde:                desde,
		Hasta:                hasta,
		CalculadoEn:          calculadoEn,
		VersionRegla:         VersionRegla,
		VentasConsideradas:   datos.ventasConsideradas,
		UnidadesConsideradas: datos.unidadesConsideradas,
		Omitidos:             datos.omitidos,
		CostoConocido:        datos.costoConocido,
		Totales: TotalesMargen{
			Ingresos:            datos.ingresos,
			Costo:               datos.costo,
			Margen:              margenTotal,
			MargenPorcentajeBps: porcentajeTotal,
		},
		Productos: items,
	}
	if err := s.persistir(ctx, "margen", desde, hasta, calculadoEn, map[string]any{
		"limite": limite,
	}, datos, resultado); err != nil {
		return Margenes{}, err
	}
	return resultado, nil
}

func (s *AnaliticaServicio) CalcularRentabilidad(ctx context.Context, desde, hasta time.Time) (Rentabilidad, error) {
	if err := validarPeriodo(desde, hasta); err != nil {
		return Rentabilidad{}, err
	}
	datos, err := s.agregar(ctx, desde, hasta)
	if err != nil {
		return Rentabilidad{}, err
	}

	margen, err := restar(datos.ingresos, datos.costo)
	if err != nil {
		return Rentabilidad{}, err
	}
	porcentaje, err := porcentajeBps(margen, datos.ingresos)
	if err != nil {
		return Rentabilidad{}, err
	}

	calculadoEn := s.reloj().UTC()
	resultado := Rentabilidad{
		Desde:                desde,
		Hasta:                hasta,
		CalculadoEn:          calculadoEn,
		VersionRegla:         VersionRegla,
		VentasConsideradas:   datos.ventasConsideradas,
		UnidadesConsideradas: datos.unidadesConsideradas,
		Omitidos:             datos.omitidos,
		CostoConocido:        datos.costoConocido,
		Ingresos:             datos.ingresos,
		Costo:                datos.costo,
		Margen:               margen,
		MargenPorcentajeBps:  porcentaje,
	}
	if err := s.persistir(ctx, "rentabilidad", desde, hasta, calculadoEn, map[string]any{}, datos, resultado); err != nil {
		return Rentabilidad{}, err
	}
	return resultado, nil
}

// agregar reúne ventas y productos en una sola pasada. Cada venta se cuenta
// una sola vez y el nombre histórico se toma de la línea de venta para no
// perder productos dados de baja o desactivados.
func (s *AnaliticaServicio) agregar(ctx context.Context, desde, hasta time.Time) (*agregado, error) {
	if s.productos == nil || s.ventas == nil {
		return nil, fmt.Errorf("%w: proveedores no configurados", ErrProveedor)
	}

	listaProductos, err := s.productos.Listar(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: productos: %v", ErrProveedor, err)
	}

	listaVentas, err := s.ventas.ListarPeriodo(ctx, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("%w: ventas: %v", ErrProveedor, err)
	}

	productosPorID := make(map[string]clientes.Producto, len(listaProductos))
	for _, producto := range listaProductos {
		productosPorID[producto.ID] = producto
	}

	datos := &agregado{porProducto: make(map[string]*acumulado), costoConocido: true}
	ventasVistas := make(map[string]struct{}, len(listaVentas))
	for _, venta := range listaVentas {
		if venta.Estado != "confirmada" {
			continue
		}
		if venta.Fecha.Before(desde) || !venta.Fecha.Before(hasta) {
			continue
		}
		if venta.ID != "" {
			if _, repetida := ventasVistas[venta.ID]; repetida {
				continue
			}
			ventasVistas[venta.ID] = struct{}{}
		}
		datos.ventasConsideradas++

		for _, detalle := range venta.Detalles {
			if detalle.Cantidad <= 0 {
				datos.omitidos++
				continue
			}

			producto, existe := productosPorID[detalle.ProductoID]
			nombre := strings.TrimSpace(detalle.Nombre)
			sku := ""
			if existe {
				if nombre == "" {
					nombre = producto.Nombre
				}
				sku = producto.SKU
			}
			if nombre == "" {
				nombre = detalle.ProductoID
			}

			unidades := int64(detalle.Cantidad)
			if err := sumar(&datos.ingresos, detalle.Subtotal); err != nil {
				return nil, err
			}
			if err := sumar(&datos.unidadesConsideradas, unidades); err != nil {
				return nil, err
			}

			acumuladoProducto := datos.porProducto[detalle.ProductoID]
			if acumuladoProducto == nil {
				acumuladoProducto = &acumulado{
					producto: clientes.Producto{
						ID:     detalle.ProductoID,
						SKU:    sku,
						Nombre: nombre,
					},
					costoConocido: true,
				}
				datos.porProducto[detalle.ProductoID] = acumuladoProducto
			}
			if err := sumar(&acumuladoProducto.unidades, unidades); err != nil {
				return nil, err
			}
			if err := sumar(&acumuladoProducto.ingresos, detalle.Subtotal); err != nil {
				return nil, err
			}
			if detalle.CostoUnitario <= 0 {
				acumuladoProducto.costoConocido = false
				datos.costoConocido = false
			} else {
				costoLinea, err := multiplicar(detalle.CostoUnitario, unidades)
				if err != nil {
					return nil, err
				}
				if err := sumar(&datos.costo, costoLinea); err != nil {
					return nil, err
				}
				if err := sumar(&acumuladoProducto.costo, costoLinea); err != nil {
					return nil, err
				}
			}
			acumuladoProducto.lineas++
		}
	}

	return datos, nil
}

func (s *AnaliticaServicio) persistir(
	ctx context.Context,
	tipo string,
	desde, hasta, calculadoEn time.Time,
	parametros map[string]any,
	datos *agregado,
	cuerpo any,
) error {
	if s.almacen == nil {
		return fmt.Errorf("%w: almacén no configurado", ErrPersistencia)
	}

	parametrosJSON, err := json.Marshal(parametros)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPersistencia, err)
	}
	payload, err := json.Marshal(cuerpo)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPersistencia, err)
	}
	margen, err := restar(datos.ingresos, datos.costo)
	if err != nil {
		return err
	}

	accion, recurso := accionYRecurso(tipo)
	auditoria := auditoriaDeContexto(ctx, accion, recurso)
	resultado := ResultadoPersistible{
		Tipo:                 tipo,
		Desde:                desde,
		Hasta:                hasta,
		CalculadoEn:          calculadoEn,
		VersionRegla:         VersionRegla,
		Parametros:           parametrosJSON,
		VentasConsideradas:   datos.ventasConsideradas,
		UnidadesConsideradas: datos.unidadesConsideradas,
		Ingresos:             datos.ingresos,
		Costo:                datos.costo,
		Margen:               margen,
		Payload:              payload,
		UsuarioID:            auditoria.UsuarioID,
		Accion:               auditoria.Accion,
		Recurso:              auditoria.Recurso,
		RequestID:            auditoria.RequestID,
	}
	if err := s.almacen.Guardar(ctx, resultado); err != nil {
		return fmt.Errorf("%w: %v", ErrPersistencia, err)
	}
	return nil
}

func accionYRecurso(tipo string) (string, string) {
	switch tipo {
	case "ranking":
		return "ranking:calcular", "/api/v1/rankings/productos"
	case "margen":
		return "rentabilidad:calcular", "/api/v1/rentabilidad/productos"
	case "rentabilidad":
		return "rentabilidad:calcular", "/api/v1/rentabilidad/total"
	default:
		return tipo + ":calcular", "/api/v1/" + tipo
	}
}

func validarPeriodo(desde, hasta time.Time) error {
	if desde.IsZero() || hasta.IsZero() || !desde.Before(hasta) {
		return ErrPeriodoInvalido
	}
	return nil
}

func aplicarLimite[T any](items []T, limite int) []T {
	if limite <= 0 || len(items) <= limite {
		return items
	}
	return items[:limite]
}

func porcentajeBps(parte, total int64) (int64, error) {
	if total == 0 {
		return 0, nil
	}
	escalado, err := multiplicar(parte, 10000)
	if err != nil {
		return 0, err
	}
	return escalado / total, nil
}

func sumar(destino *int64, valor int64) error {
	if valor > 0 && *destino > math.MaxInt64-valor {
		return ErrDesbordamiento
	}
	if valor < 0 && *destino < math.MinInt64-valor {
		return ErrDesbordamiento
	}
	*destino += valor
	return nil
}

func restar(a, b int64) (int64, error) {
	if b > 0 && a < math.MinInt64+b {
		return 0, ErrDesbordamiento
	}
	if b < 0 && a > math.MaxInt64+b {
		return 0, ErrDesbordamiento
	}
	return a - b, nil
}

func multiplicar(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	if a == math.MinInt64 && b == -1 {
		return 0, ErrDesbordamiento
	}
	if b == math.MinInt64 && a == -1 {
		return 0, ErrDesbordamiento
	}
	resultado := a * b
	if resultado/b != a {
		return 0, ErrDesbordamiento
	}
	return resultado, nil
}
