package clientes

import (
	"context"
	"errors"
	"fmt"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/productosapi"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/transporte"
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
	api productosapi.Client
}

func NuevoClienteProductos(baseURL string) *ClienteProductos {
	return &ClienteProductos{api: productosapi.Client{
		Client: transporte.Nuevo(baseURL),
	}}
}

func (c *ClienteProductos) Listar(ctx context.Context) ([]Producto, error) {
	resp, err := c.api.ListarProductos(ctx, productosapi.ListarProductosParams{}, editarSolicitudProveedor)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExterno, err)
	}
	var cuerpo listarProductosRespuesta
	if err := leerJSONProveedor(resp, "listar productos", &cuerpo); err != nil {
		return nil, err
	}
	return cuerpo.Productos, nil
}
