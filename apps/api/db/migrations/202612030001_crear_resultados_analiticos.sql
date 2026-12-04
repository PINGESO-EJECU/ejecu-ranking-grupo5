-- +goose Up
CREATE TABLE resultados_analiticos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tipo text NOT NULL CHECK (tipo IN ('ranking', 'margen', 'rentabilidad')),
    desde timestamptz NOT NULL,
    hasta timestamptz NOT NULL,
    calculado_en timestamptz NOT NULL DEFAULT now(),
    version_regla smallint NOT NULL,
    parametros jsonb NOT NULL DEFAULT '{}'::jsonb,
    ventas_consideradas bigint NOT NULL DEFAULT 0,
    unidades_consideradas bigint NOT NULL DEFAULT 0,
    ingresos bigint NOT NULL DEFAULT 0,
    costo bigint NOT NULL DEFAULT 0,
    margen bigint NOT NULL DEFAULT 0,
    payload jsonb NOT NULL,
    CHECK (desde < hasta)
);

CREATE INDEX resultados_analiticos_periodo_idx
    ON resultados_analiticos (tipo, desde, hasta, calculado_en DESC);

-- +goose Down
DROP TABLE resultados_analiticos;
