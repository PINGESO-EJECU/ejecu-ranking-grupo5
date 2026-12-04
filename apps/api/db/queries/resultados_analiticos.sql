-- name: GuardarResultadoAnalitico :one
INSERT INTO resultados_analiticos (
    tipo,
    desde,
    hasta,
    calculado_en,
    version_regla,
    parametros,
    ventas_consideradas,
    unidades_consideradas,
    ingresos,
    costo,
    margen,
    payload
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING id;
