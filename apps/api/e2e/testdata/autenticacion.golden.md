# Autenticación JWT

- Salud sin token: healthz 200, readyz 200
- Ranking sin token: 401 problem+json
- Token vencido o mal formado: 401
- Token sin permiso: 403 problem+json
- Token EdDSA con ranking:consultar: 200
