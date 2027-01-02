package transporte

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Editor func(context.Context, *http.Request) error

// Client comparte la creación y ejecución de solicitudes entre proveedores.
type Client struct {
	base string
	http *http.Client
}

func Nuevo(base string) Client {
	return Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 5 * time.Second}}
}

func Agregar[T any](consulta url.Values, nombre string, valor *T) {
	if valor != nil {
		consulta.Set(nombre, fmt.Sprint(*valor))
	}
}

func (c Client) Solicitar(ctx context.Context, metodo, ruta string, consulta url.Values, cuerpo any, editar Editor) (*http.Response, error) {
	destino := c.base + ruta
	if len(consulta) > 0 {
		destino += "?" + consulta.Encode()
	}

	var datos []byte
	if cuerpo != nil {
		dato, err := json.Marshal(cuerpo)
		if err != nil {
			return nil, err
		}
		datos = dato
	}

	req, err := http.NewRequestWithContext(ctx, metodo, destino, bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if editar != nil {
		if err := editar(ctx, req); err != nil {
			return nil, err
		}
	}
	return c.http.Do(req)
}
