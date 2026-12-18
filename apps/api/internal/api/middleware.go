package api

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/sesion"
)

// ConCredencial copia la sesión entrante y el X-Request-Id al contexto para
// que los clientes de Productos y Ventas puedan reenviarlos y la auditoría
// registre la correlación de la solicitud.
func ConCredencial(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		credencial := clientes.Credencial{RequestID: r.Header.Get("X-Request-Id")}
		if cookie, err := r.Cookie("sesion"); err == nil && cookie.Value != "" {
			credencial.Token = cookie.Value
			credencial.EsCookie = true
		} else if autorizacion := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(autorizacion), "bearer ") {
			credencial.Token = strings.TrimSpace(autorizacion[len("bearer "):])
		}
		ctx := clientes.ConCredencial(r.Context(), credencial)
		datos := sesion.DeContexto(ctx)
		datos.RequestID = credencial.RequestID
		ctx = sesion.Con(ctx, datos)
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Recuperar convierte un pánico en un 500 RFC 9457 sin traza para el cliente.
// La traza solo va al log, junto al X-Request-Id que asigna el registro de cmd/api.
// http.ErrAbortHandler se relanza: es la señal estándar para abortar la respuesta.
func Recuperar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recuperado := recover()
			if recuperado == nil {
				return
			}
			if err, ok := recuperado.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(recuperado)
			}
			slog.Error("pánico controlado",
				"request_id", w.Header().Get("X-Request-Id"),
				"ruta", r.URL.Path,
				"traza", string(debug.Stack()),
			)
			escribirProblem(w, http.StatusInternalServerError, "error interno", "ocurrió un error inesperado")
		}()
		siguiente.ServeHTTP(w, r)
	})
}
