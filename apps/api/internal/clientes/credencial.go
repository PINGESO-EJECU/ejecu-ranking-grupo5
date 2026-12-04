package clientes

import (
	"context"
	"net/http"
)

type claveContexto int

const claveCredencial claveContexto = 0

// Credencial viaja en el contexto de la solicitud para reenviar la sesión del
// usuario y el identificador de correlación a los servicios de los que depende
// este módulo.
type Credencial struct {
	Token     string
	EsCookie  bool
	RequestID string
}

func ConCredencial(ctx context.Context, credencial Credencial) context.Context {
	return context.WithValue(ctx, claveCredencial, credencial)
}

func CredencialDeContexto(ctx context.Context) (Credencial, bool) {
	credencial, ok := ctx.Value(claveCredencial).(Credencial)
	return credencial, ok
}

func aplicarCredencial(req *http.Request, ctx context.Context) {
	credencial, _ := CredencialDeContexto(ctx)
	if credencial.Token != "" {
		if credencial.EsCookie {
			req.AddCookie(&http.Cookie{Name: "sesion", Value: credencial.Token})
		} else {
			req.Header.Set("Authorization", "Bearer "+credencial.Token)
		}
	}
	if credencial.RequestID != "" {
		req.Header.Set("X-Request-Id", credencial.RequestID)
	}
	req.Header.Set("Accept", "application/json")
}
