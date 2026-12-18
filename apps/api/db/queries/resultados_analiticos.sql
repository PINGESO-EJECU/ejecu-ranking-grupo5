-- name: GuardarResultadoAnalitico :one
WITH resultado AS (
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
    RETURNING id
), auditoria AS (
    INSERT INTO auditoria (
        usuario_id,
        accion,
        recurso,
        recurso_id,
        request_id,
        parametros,
        resultado,
        creada_en
    )
    SELECT $13, $14, $15, resultado.id, $16, $6, $12, $4
    FROM resultado
)
SELECT id FROM resultado;
