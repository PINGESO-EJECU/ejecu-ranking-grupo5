// Adaptador HTTP tipado contra el contrato de Ventas (Grupo 9).
// El listado del Grupo 9 viene ordenado por fecha descendente y solo incluye
// ventas confirmadas. Se pagina de a 100 y se corta al superar el período
// pedido para no leer la base completa sin necesidad.
package clientes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	tamanoPaginaVentas  = 100
	maximoPaginasVentas = 10000
)

type Detalle struct {
	ProductoID     string `json:"producto_id"`
	Nombre         string `json:"nombre"`
	Cantidad       int32  `json:"cantidad"`
	PrecioUnitario int64  `json:"precio_unitario"`
	CostoUnitario  int64  `json:"costo_unitario"`
	Subtotal       int64  `json:"subtotal"`
}

type Venta struct {
	ID         string    `json:"id"`
	VendedorID string    `json:"vendedor_id"`
	Fecha      time.Time `json:"fecha"`
	MedioPago  string    `json:"medio_pago"`
	Estado     string    `json:"estado"`
	Total      int64     `json:"total"`
	Detalles   []Detalle `json:"detalles"`
}

type ClienteVentas struct {
	baseURL string
	http    *http.Client
}

func NuevoClienteVentas(baseURL string) *ClienteVentas {
	return &ClienteVentas{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

// ListarPeriodo devuelve las ventas dentro de [desde, hasta). El servicio
// vuelve a filtrar por seguridad, pero el cliente ya descarta lo que no
// corresponde al período y evita repetir una venta si la paginación por
// desplazamiento la entrega más de una vez.
func (c *ClienteVentas) ListarPeriodo(ctx context.Context, desde, hasta time.Time) ([]Venta, error) {
	ventas := make([]Venta, 0)
	vistas := make(map[string]struct{})

	for pagina := 0; ; pagina++ {
		if pagina >= maximoPaginasVentas {
			return nil, fmt.Errorf("%w: el volumen de ventas supera el máximo soportado", ErrExterno)
		}

		consulta := url.Values{}
		consulta.Set("limite", strconv.Itoa(tamanoPaginaVentas))
		consulta.Set("desplazamiento", strconv.Itoa(pagina*tamanoPaginaVentas))

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/ventas?"+consulta.Encode(), nil)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrExterno, err)
		}
		aplicarCredencial(req, ctx)

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrExterno, err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("%w: ventas respondió %d", ErrExterno, resp.StatusCode)
		}

		var lote []Venta
		err = json.NewDecoder(io.LimitReader(resp.Body, limiteRespuesta)).Decode(&lote)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrExterno, err)
		}

		if len(lote) == 0 {
			break
		}

		hayAnteriores := false
		for _, venta := range lote {
			if venta.Fecha.Before(desde) {
				hayAnteriores = true
				continue
			}
			if !venta.Fecha.Before(hasta) {
				continue
			}
			if venta.ID != "" {
				if _, repetida := vistas[venta.ID]; repetida {
					continue
				}
				vistas[venta.ID] = struct{}{}
			}
			ventas = append(ventas, venta)
		}

		if len(lote) < tamanoPaginaVentas || hayAnteriores {
			break
		}
	}

	return ventas, nil
}
