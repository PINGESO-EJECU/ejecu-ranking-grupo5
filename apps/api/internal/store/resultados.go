package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/repository"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/service"
)

type Resultados struct {
	consultas *repository.Queries
}

func NuevoResultados(consultas *repository.Queries) *Resultados {
	return &Resultados{consultas: consultas}
}

func (s *Resultados) Guardar(ctx context.Context, resultado service.ResultadoPersistible) error {
	_, err := s.consultas.GuardarResultadoAnalitico(ctx, repository.GuardarResultadoAnaliticoParams{
		Tipo:                 resultado.Tipo,
		Desde:                pgtype.Timestamptz{Time: resultado.Desde, Valid: true},
		Hasta:                pgtype.Timestamptz{Time: resultado.Hasta, Valid: true},
		CalculadoEn:          pgtype.Timestamptz{Time: resultado.CalculadoEn, Valid: true},
		VersionRegla:         int16(resultado.VersionRegla),
		Parametros:           resultado.Parametros,
		VentasConsideradas:   resultado.VentasConsideradas,
		UnidadesConsideradas: resultado.UnidadesConsideradas,
		Ingresos:             resultado.Ingresos,
		Costo:                resultado.Costo,
		Margen:               resultado.Margen,
		Payload:              resultado.Payload,
		UsuarioID:            resultado.UsuarioID,
		Accion:               resultado.Accion,
		Recurso:              resultado.Recurso,
		RequestID:            resultado.RequestID,
	})
	if err != nil {
		return fmt.Errorf("guardar resultado analítico: %w", err)
	}
	return nil
}
