package sesion

import (
	"context"
	"slices"
)

type Datos struct {
	UsuarioID string
	Permisos  []string
	RequestID string
}

type claveContexto int

const claveSesion claveContexto = 0

func Con(ctx context.Context, datos Datos) context.Context {
	return context.WithValue(ctx, claveSesion, datos)
}

func DeContexto(ctx context.Context) Datos {
	datos, _ := ctx.Value(claveSesion).(Datos)
	return datos
}

func (d Datos) TienePermiso(permiso string) bool {
	return slices.Contains(d.Permisos, permiso)
}
