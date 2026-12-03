package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const fechaSimulada = "2026-11-10"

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

func registrarRentabilidad(api huma.API, ambiente string) {
	doc := api.OpenAPI()
	if doc.Components.SecuritySchemes == nil {
		doc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	doc.Components.SecuritySchemes["sesion"] = &huma.SecurityScheme{Type: "apiKey", In: "cookie", Name: "sesion"}
	operacion := func(id, ruta, resumen, descripcion, etiqueta string) huma.Operation {
		return huma.Operation{
			OperationID: id,
			Method:      http.MethodGet,
			Path:        ruta,
			Summary:     resumen,
			Description: descripcion + " Respuesta simulada fuera de producción hasta integrar los datos reales.",
			Tags:        []string{etiqueta},
			Security:    []map[string][]string{{"sesion": {}}},
			Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity, http.StatusInternalServerError, http.StatusServiceUnavailable},
		}
	}

	huma.Register(api, operacion("obtenerRankingProductos", "/api/v1/rankings/productos",
		"Consulta el ranking de productos", "Orden descendente por unidades vendidas y ascendente por UUID en caso de empate.", "Ranking"),
		func(_ context.Context, entrada *RankingProductosEntrada) (*RankingProductosSalida, error) {
			incluye, err := validarPeriodoSimulado(entrada.PeriodoRentabilidad, ambiente)
			if err != nil {
				return nil, err
			}
			filas := []RankingProducto{}
			if incluye {
				filas = []RankingProducto{
					{1, "11111111-1111-4111-8111-111111111111", "Café americano", 84},
					{2, "22222222-2222-4222-8222-222222222222", "Té verde", 52},
				}
				if entrada.Limite < len(filas) {
					filas = filas[:entrada.Limite]
				}
			}
			return &RankingProductosSalida{Body: filas}, nil
		})

	huma.Register(api, operacion("obtenerMargenesPorProducto", "/api/v1/rentabilidad/productos",
		"Consulta ingresos, costos y margen por producto", "Montos en CLP. Falta acordar el tratamiento de IVA, descuentos y estados de ventas con G9.", "Rentabilidad"),
		func(_ context.Context, entrada *MargenesProductosEntrada) (*MargenesProductosSalida, error) {
			incluye, err := validarPeriodoSimulado(entrada.PeriodoRentabilidad, ambiente)
			if err != nil {
				return nil, err
			}
			filas := []MargenProducto{}
			if incluye {
				costo, margen := int64(126000), int64(84000)
				filas = []MargenProducto{
					{ProductoID: "11111111-1111-4111-8111-111111111111", Nombre: "Café americano", IngresosCLP: 210000, CostosCLP: &costo, MargenCLP: &margen},
					{ProductoID: "22222222-2222-4222-8222-222222222222", Nombre: "Té verde", IngresosCLP: 130000},
				}
				if entrada.IncluirPorcentaje {
					porcentaje := 40.0
					conocido := &porcentaje
					var desconocido *float64
					filas[0].MargenPorcentaje = &conocido
					filas[1].MargenPorcentaje = &desconocido
				}
			}
			return &MargenesProductosSalida{Body: filas}, nil
		})

	huma.Register(api, operacion("obtenerRentabilidadTotal", "/api/v1/rentabilidad/total",
		"Consulta el resumen de rentabilidad del período", "La suma de márgenes es provisional. Si falta un costo, el costo total y el resultado son null.", "Rentabilidad"),
		func(_ context.Context, entrada *PeriodoRentabilidad) (*RentabilidadTotalSalida, error) {
			incluye, err := validarPeriodoSimulado(*entrada, ambiente)
			if err != nil {
				return nil, err
			}
			if incluye {
				return &RentabilidadTotalSalida{Body: RentabilidadTotal{IngresosTotalesCLP: 340000}}, nil
			}
			cero := int64(0)
			return &RentabilidadTotalSalida{Body: RentabilidadTotal{CostosTotalesCLP: &cero, ResultadoTotalCLP: &cero}}, nil
		})
}

func validarPeriodoSimulado(periodo PeriodoRentabilidad, ambiente string) (bool, error) {
	desde, errDesde := time.Parse(time.DateOnly, periodo.Desde)
	hasta, errHasta := time.Parse(time.DateOnly, periodo.Hasta)
	if errDesde != nil || errHasta != nil || hasta.Before(desde) {
		return false, huma.Error400BadRequest("desde y hasta deben ser fechas válidas y hasta debe ser igual o posterior a desde")
	}
	if ambiente == "prod" {
		return false, huma.Error503ServiceUnavailable("Los datos de rentabilidad todavía no están disponibles")
	}
	return periodo.Desde <= fechaSimulada && fechaSimulada <= periodo.Hasta, nil
}
