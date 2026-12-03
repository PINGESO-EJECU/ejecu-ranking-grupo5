package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/service"
)

type RankingEntrada struct {
	Desde  time.Time `query:"desde" required:"true" format:"date-time" doc:"Inicio del período (inclusive), RFC 3339"`
	Hasta  time.Time `query:"hasta" required:"true" format:"date-time" doc:"Fin del período (exclusivo), RFC 3339"`
	Limite int       `query:"limite" default:"10" minimum:"1" maximum:"100" doc:"Cantidad máxima de productos"`
}

type RankingSalida struct {
	Body service.Ranking
}

type MargenesEntrada struct {
	Desde  time.Time `query:"desde" required:"true" format:"date-time" doc:"Inicio del período (inclusive), RFC 3339"`
	Hasta  time.Time `query:"hasta" required:"true" format:"date-time" doc:"Fin del período (exclusivo), RFC 3339"`
	Limite int       `query:"limite" default:"50" minimum:"1" maximum:"100" doc:"Cantidad máxima de productos"`
}

type MargenesSalida struct {
	Body service.Margenes
}

type RentabilidadEntrada struct {
	Desde time.Time `query:"desde" required:"true" format:"date-time" doc:"Inicio del período (inclusive), RFC 3339"`
	Hasta time.Time `query:"hasta" required:"true" format:"date-time" doc:"Fin del período (exclusivo), RFC 3339"`
}

type RentabilidadSalida struct {
	Body service.Rentabilidad
}

func registrarAnalitica(api huma.API, svc *service.AnaliticaServicio) {
	huma.Register(api, huma.Operation{
		OperationID: "listarRankingProductos",
		Method:      http.MethodGet,
		Path:        "/api/v1/rankings/productos",
		Summary:     "Ranking de productos más vendidos por unidades",
		Tags:        []string{"Ranking"},
		Errors:      []int{422, 500, 503},
	}, func(ctx context.Context, entrada *RankingEntrada) (*RankingSalida, error) {
		resultado, err := svc.CalcularRanking(ctx, entrada.Desde, entrada.Hasta, entrada.Limite)
		if err != nil {
			return nil, problemaAnalitica(err)
		}
		return &RankingSalida{Body: resultado}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "listarMargenesProductos",
		Method:      http.MethodGet,
		Path:        "/api/v1/margenes/productos",
		Summary:     "Margen por producto usando el costo histórico de la venta",
		Tags:        []string{"Márgenes"},
		Errors:      []int{422, 500, 503},
	}, func(ctx context.Context, entrada *MargenesEntrada) (*MargenesSalida, error) {
		resultado, err := svc.CalcularMargenes(ctx, entrada.Desde, entrada.Hasta, entrada.Limite)
		if err != nil {
			return nil, problemaAnalitica(err)
		}
		return &MargenesSalida{Body: resultado}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "obtenerRentabilidad",
		Method:      http.MethodGet,
		Path:        "/api/v1/rentabilidades",
		Summary:     "Rentabilidad total del período",
		Tags:        []string{"Rentabilidad"},
		Errors:      []int{422, 500, 503},
	}, func(ctx context.Context, entrada *RentabilidadEntrada) (*RentabilidadSalida, error) {
		resultado, err := svc.CalcularRentabilidad(ctx, entrada.Desde, entrada.Hasta)
		if err != nil {
			return nil, problemaAnalitica(err)
		}
		return &RentabilidadSalida{Body: resultado}, nil
	})
}

func problemaAnalitica(err error) error {
	switch {
	case errors.Is(err, service.ErrPeriodoInvalido):
		return huma.Error422UnprocessableEntity("El período debe tener una fecha de inicio anterior a la fecha de término.")
	case errors.Is(err, service.ErrProveedor):
		return huma.Error503ServiceUnavailable("Un proveedor de datos no está disponible; intente nuevamente.")
	default:
		return huma.Error500InternalServerError("No se pudo calcular el resultado.")
	}
}
