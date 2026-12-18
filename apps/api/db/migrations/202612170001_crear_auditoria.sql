-- +goose Up
CREATE TABLE auditoria (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id text NOT NULL,
    accion text NOT NULL,
    recurso text NOT NULL,
    recurso_id uuid,
    request_id text NOT NULL DEFAULT '',
    parametros jsonb NOT NULL DEFAULT '{}'::jsonb,
    resultado jsonb NOT NULL,
    creada_en timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX auditoria_creada_en_idx
    ON auditoria (creada_en DESC);

CREATE INDEX auditoria_usuario_idx
    ON auditoria (usuario_id, creada_en DESC);

-- +goose Down
DROP TABLE auditoria;
