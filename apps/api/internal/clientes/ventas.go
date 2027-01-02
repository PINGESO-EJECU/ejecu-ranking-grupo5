package clientes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/transporte"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/ventasapi"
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
	api ventasapi.Client
}

func NuevoClienteVentas(baseURL string) *ClienteVentas {
	return &ClienteVentas{api: ventasapi.Client{
		Client: transporte.Nuevo(baseURL),
	}}
}

// ListarPeriodo devuelve ventas confirmadas en [desde, hasta). G9 lista
// resúmenes, por lo que el costo histórico se obtiene del detalle de la venta.
func (c *ClienteVentas) ListarPeriodo(ctx context.Context, desde, hasta time.Time) ([]Venta, error) {
	ventas := make([]Venta, 0)
	vistas := make(map[string]struct{})
	inicio, fin := desde.Format(time.RFC3339Nano), hasta.Format(time.RFC3339Nano)
	tamano := int32(tamanoPaginaVentas)

	for pagina := int32(1); pagina <= maximoPaginasVentas; pagina++ {
		resp, err := c.api.ListarVentas(ctx, ventasapi.ListarVentasParams{
			Desde: &inicio, Hasta: &fin, Pagina: &pagina, Tamano: &tamano,
		}, editarSolicitudProveedor)
		if err != nil {
			return nil, fmt.Errorf("%w: listar ventas: %v", ErrExterno, err)
		}
		var lote ventasapi.PaginaVentas
		if err := leerJSONProveedor(resp, "listar ventas", &lote); err != nil {
			return nil, err
		}
		if lote.Pagina != pagina || lote.Tamano < 1 || lote.Total < 0 {
			return nil, fmt.Errorf("%w: paginación inesperada en G9", ErrExterno)
		}

		if lote.Items != nil {
			for _, item := range *lote.Items {
				// El listado vigente de G9 expone "emitida"; su detalle conserva "confirmada".
				vigente := item.Estado == "emitida" || item.Estado == "confirmada"
				if !vigente || item.Fecha.Before(desde) || !item.Fecha.Before(hasta) {
					continue
				}
				if item.Id == [16]byte{} {
					return nil, fmt.Errorf("%w: venta sin identificador", ErrExterno)
				}
				id := item.Id.String()
				if _, repetida := vistas[id]; repetida {
					continue
				}
				vistas[id] = struct{}{}

				venta, err := c.consultarVenta(ctx, item)
				if err != nil {
					return nil, err
				}
				if venta.Estado == "confirmada" && !venta.Fecha.Before(desde) && venta.Fecha.Before(hasta) {
					ventas = append(ventas, venta)
				}
			}
		}
		hastaPaginaAnterior := int64(pagina-1) * int64(lote.Tamano)
		if (lote.Items == nil || len(*lote.Items) == 0) && hastaPaginaAnterior < int64(lote.Total) {
			return nil, fmt.Errorf("%w: página vacía antes del fin del listado de G9", ErrExterno)
		}
		if hastaPaginaAnterior+int64(lote.Tamano) >= int64(lote.Total) {
			return ventas, nil
		}
	}

	return nil, fmt.Errorf("%w: el volumen de ventas supera el máximo soportado", ErrExterno)
}

func (c *ClienteVentas) consultarVenta(ctx context.Context, item ventasapi.VentaListado) (Venta, error) {
	resp, err := c.api.ConsultarVenta(ctx, item.Id, editarSolicitudProveedor)
	if err != nil {
		return Venta{}, fmt.Errorf("%w: consultar detalle de venta: %v", ErrExterno, err)
	}
	var dato ventasapi.Venta
	if err := leerJSONProveedor(resp, "consultar detalle de venta", &dato); err != nil {
		return Venta{}, err
	}
	if dato.Id != item.Id {
		return Venta{}, fmt.Errorf("%w: el detalle no coincide con la venta solicitada", ErrExterno)
	}
	salida := Venta{
		ID: dato.Id.String(), VendedorID: dato.VendedorId.String(), Fecha: dato.Fecha,
		MedioPago: dato.MedioPago, Estado: dato.Estado, Total: dato.Total,
	}
	if dato.Detalles != nil {
		salida.Detalles = make([]Detalle, 0, len(*dato.Detalles))
		for _, d := range *dato.Detalles {
			salida.Detalles = append(salida.Detalles, Detalle{
				ProductoID: d.ProductoId.String(), Nombre: d.Nombre, Cantidad: d.Cantidad,
				PrecioUnitario: d.PrecioUnitario, CostoUnitario: d.CostoUnitario, Subtotal: d.Subtotal,
			})
		}
	}
	return salida, nil
}

func editarSolicitudProveedor(ctx context.Context, req *http.Request) error {
	aplicarCredencial(req, ctx)
	return nil
}

func leerJSONProveedor(resp *http.Response, operacion string, destino any) error {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s respondió %d", ErrExterno, operacion, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, limiteRespuesta)).Decode(destino); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrExterno, operacion, err)
	}
	return nil
}
