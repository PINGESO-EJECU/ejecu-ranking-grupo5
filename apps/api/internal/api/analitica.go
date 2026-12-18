package api

import (
	"context"
	"errors"
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/service"
)

const zonaRentabilidad = "America/Santiago"

type PeriodoRentabilidad struct {
	Desde string `query:"desde" required:"true" format:"date" example:"2026-11-01" doc:"Fecha inicial inclusiva en America/Santiago"`
	Hasta string `query:"hasta" required:"true" format:"date" example:"2026-11-30" doc:"Fecha final inclusiva en America/Santiago"`
}

type RankingProductosEntrada struct {
	PeriodoRentabilidad
	Limite int `query:"limite" default:"10" minimum:"1" maximum:"100" doc:"Máximo de productos en el ranking"`
}

type MargenesProductosEntrada struct {
	PeriodoRentabilidad
	IncluirPorcentaje bool `query:"incluir_porcentaje" default:"false" doc:"Incluye el porcentaje de margen (puede ser null); por defecto se omite"`
}

type RankingProducto struct {
	Posicion         int    `json:"posicion" minimum:"1"`
	ProductoID       string `json:"producto_id" format:"uuid" doc:"UUID del producto de G3, registrado en el detalle de venta de G9"`
	Nombre           string `json:"nombre" doc:"Nombre registrado en el detalle de venta de G9"`
	UnidadesVendidas int64  `json:"unidades_vendidas" minimum:"0"`
}

type MargenProducto struct {
	ProductoID       string    `json:"producto_id" format:"uuid"`
	Nombre           string    `json:"nombre"`
	IngresosCLP      int64     `json:"ingresos_clp"`
	CostosCLP        *int64    `json:"costos_clp" nullable:"true" doc:"Null si falta el costo histórico"`
	MargenCLP        *int64    `json:"margen_clp" nullable:"true" doc:"Ingresos menos costos; null si falta el costo"`
	MargenPorcentaje **float64 `json:"margen_porcentaje,omitempty" nullable:"true" doc:"Solo con incluir_porcentaje=true; null si el margen falta o los ingresos son cero"`
}

type RentabilidadTotal struct {
	IngresosTotalesCLP int64  `json:"ingresos_totales_clp"`
	CostosTotalesCLP   *int64 `json:"costos_totales_clp" nullable:"true"`
	ResultadoTotalCLP  *int64 `json:"resultado_total_clp" nullable:"true" doc:"Suma de márgenes como propuesta; null si faltan costos"`
}

type RankingProductosSalida struct {
	Body []RankingProducto `nullable:"false"`
}
type MargenesProductosSalida struct {
	Body []MargenProducto `nullable:"false"`
}
type RentabilidadTotalSalida struct{ Body RentabilidadTotal }

func registrarAnalitica(api huma.API, svc *service.AnaliticaServicio) {
	doc := api.OpenAPI()
	if doc.Components.SecuritySchemes == nil {
		doc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	doc.Components.SecuritySchemes["sesion"] = &huma.SecurityScheme{Type: "apiKey", In: "cookie", Name: "sesion"}
	operacion := func(id, ruta, resumen, descripcion, etiqueta string) huma.Operation {
		permiso, definido := permisoPara(http.MethodGet, ruta)
		if !definido {
			panic("operación de analítica sin permiso: " + ruta)
		}
		return huma.Operation{
			Extensions:  map[string]any{"x-permiso": permiso},
			OperationID: id,
			Method:      http.MethodGet,
			Path:        ruta,
			Summary:     resumen,
			Description: descripcion,
			Tags:        []string{etiqueta},
			Security:    []map[string][]string{{"sesion": {}}},
			Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError, http.StatusServiceUnavailable},
		}
	}

	huma.Register(api, operacion("obtenerRankingProductos", "/api/v1/rankings/productos",
		"Consulta el ranking de productos", "Orden descendente por unidades vendidas y ascendente por UUID en caso de empate.", "Ranking"),
		func(ctx context.Context, entrada *RankingProductosEntrada) (*RankingProductosSalida, error) {
			desde, hasta, err := rangoRentabilidad(entrada.PeriodoRentabilidad)
			if err != nil {
				return nil, err
			}
			if svc == nil {
				return nil, huma.Error503ServiceUnavailable("Los datos de rentabilidad todavía no están disponibles")
			}
			resultado, err := svc.CalcularRanking(ctx, desde, hasta, entrada.Limite)
			if err != nil {
				return nil, problemaAnalitica(err)
			}
			filas := make([]RankingProducto, 0, len(resultado.Productos))
			for _, producto := range resultado.Productos {
				filas = append(filas, RankingProducto{
					Posicion:         producto.Posicion,
					ProductoID:       producto.ProductoID,
					Nombre:           producto.Nombre,
					UnidadesVendidas: producto.Unidades,
				})
			}
			return &RankingProductosSalida{Body: filas}, nil
		})

	huma.Register(api, operacion("obtenerMargenesPorProducto", "/api/v1/rentabilidad/productos",
		"Consulta ingresos, costos y margen por producto", "Montos en CLP. Falta acordar el tratamiento de IVA, descuentos y estados de ventas con G9.", "Rentabilidad"),
		func(ctx context.Context, entrada *MargenesProductosEntrada) (*MargenesProductosSalida, error) {
			desde, hasta, err := rangoRentabilidad(entrada.PeriodoRentabilidad)
			if err != nil {
				return nil, err
			}
			if svc == nil {
				return nil, huma.Error503ServiceUnavailable("Los datos de rentabilidad todavía no están disponibles")
			}
			resultado, err := svc.CalcularMargenes(ctx, desde, hasta, 0)
			if err != nil {
				return nil, problemaAnalitica(err)
			}
			filas := make([]MargenProducto, 0, len(resultado.Productos))
			for _, producto := range resultado.Productos {
				fila := MargenProducto{
					ProductoID:  producto.ProductoID,
					Nombre:      producto.Nombre,
					IngresosCLP: producto.Ingresos,
				}
				if producto.CostoConocido {
					costo := producto.Costo
					margen := producto.Margen
					fila.CostosCLP = &costo
					fila.MargenCLP = &margen
				}
				if entrada.IncluirPorcentaje {
					if producto.CostoConocido && producto.Ingresos != 0 {
						porcentaje := float64(producto.Margen) * 100 / float64(producto.Ingresos)
						fila.MargenPorcentaje = opcionalPorcentaje(&porcentaje)
					} else {
						fila.MargenPorcentaje = opcionalPorcentaje(nil)
					}
				}
				filas = append(filas, fila)
			}
			return &MargenesProductosSalida{Body: filas}, nil
		})

	huma.Register(api, operacion("obtenerRentabilidadTotal", "/api/v1/rentabilidad/total",
		"Consulta el resumen de rentabilidad del período", "La suma de márgenes es provisional. Si falta un costo, el costo total y el resultado son null.", "Rentabilidad"),
		func(ctx context.Context, entrada *PeriodoRentabilidad) (*RentabilidadTotalSalida, error) {
			desde, hasta, err := rangoRentabilidad(*entrada)
			if err != nil {
				return nil, err
			}
			if svc == nil {
				return nil, huma.Error503ServiceUnavailable("Los datos de rentabilidad todavía no están disponibles")
			}
			resultado, err := svc.CalcularRentabilidad(ctx, desde, hasta)
			if err != nil {
				return nil, problemaAnalitica(err)
			}
			salida := &RentabilidadTotalSalida{Body: RentabilidadTotal{IngresosTotalesCLP: resultado.Ingresos}}
			if resultado.CostoConocido {
				costo := resultado.Costo
				margen := resultado.Margen
				salida.Body.CostosTotalesCLP = &costo
				salida.Body.ResultadoTotalCLP = &margen
			}
			return salida, nil
		})
}

func rangoRentabilidad(periodo PeriodoRentabilidad) (time.Time, time.Time, error) {
	zona, err := time.LoadLocation(zonaRentabilidad)
	if err != nil {
		return time.Time{}, time.Time{}, huma.Error500InternalServerError("No se pudo interpretar la zona horaria.")
	}
	desde, errDesde := time.ParseInLocation(time.DateOnly, periodo.Desde, zona)
	hastaInclusivo, errHasta := time.ParseInLocation(time.DateOnly, periodo.Hasta, zona)
	if errDesde != nil || errHasta != nil || hastaInclusivo.Before(desde) {
		return time.Time{}, time.Time{}, huma.Error400BadRequest("desde y hasta deben ser fechas válidas y hasta debe ser igual o posterior a desde")
	}
	return desde, hastaInclusivo.AddDate(0, 0, 1), nil
}

func opcionalPorcentaje(valor *float64) **float64 {
	return &valor
}

func problemaAnalitica(err error) error {
	switch {
	case errors.Is(err, service.ErrPeriodoInvalido):
		return huma.Error400BadRequest("El período debe tener una fecha de inicio anterior a la fecha de término.")
	case errors.Is(err, service.ErrProveedor):
		return huma.Error503ServiceUnavailable("Un proveedor de datos no está disponible; intente nuevamente.")
	default:
		return huma.Error500InternalServerError("No se pudo calcular el resultado.")
	}
}
