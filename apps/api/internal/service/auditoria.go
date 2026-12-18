package service

import (
	"context"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/sesion"
)

type Auditoria struct {
	UsuarioID string
	RequestID string
	Accion    string
	Recurso   string
}

func auditoriaDeContexto(ctx context.Context, accion, recurso string) Auditoria {
	datos := sesion.DeContexto(ctx)
	usuario := datos.UsuarioID
	if usuario == "" {
		usuario = "anonimo"
	}
	return Auditoria{
		UsuarioID: usuario,
		RequestID: datos.RequestID,
		Accion:    accion,
		Recurso:   recurso,
	}
}
