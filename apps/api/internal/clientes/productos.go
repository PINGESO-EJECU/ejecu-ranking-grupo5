// Adaptadores HTTP tipados contra el contrato de Productos (Grupo 3).
// Cuando el Grupo 3 publique su contrato definitivo, este archivo se puede
// reemplazar por un cliente generado con oapi-codegen sin cambiar el servicio.
package clientes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const limiteRespuesta = 8 << 20

var ErrExterno = errors.New("proveedor no disponible")

type Producto struct {
	ID             string `json:"id"`
	SKU            string `json:"sku"`
	DepartamentoID string `json:"departamento_id"`
	Nombre         string `json:"nombre"`
	CostoUnitario  int64  `json:"costo_unitario"`
	PrecioVenta    *int64 `json:"precio_venta"`
	TipoImpuesto   string `json:"tipo_impuesto"`
	PermiteVenta   bool   `json:"permite_venta"`
	Activo         bool   `json:"activo"`
}

type listarProductosRespuesta struct {
	Productos []Producto `json:"productos"`
	Total     int64      `json:"total"`
}

type ClienteProductos struct {
	baseURL string
	http    *http.Client
}

func NuevoClienteProductos(baseURL string) *ClienteProductos {
	return &ClienteProductos{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *ClienteProductos) Listar(ctx context.Context) ([]Producto, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/productos", nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExterno, err)
	}
	aplicarCredencial(req, ctx)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExterno, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: productos respondió %d", ErrExterno, resp.StatusCode)
	}

	var cuerpo listarProductosRespuesta
	if err := json.NewDecoder(io.LimitReader(resp.Body, limiteRespuesta)).Decode(&cuerpo); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExterno, err)
	}
	return cuerpo.Productos, nil
}
