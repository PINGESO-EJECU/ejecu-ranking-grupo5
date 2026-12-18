# Overrides de pnpm

`pnpm-workspace.yaml` fija versiones transitivas mediante `overrides`. No son
dependencias directas: se fijan para que la instalación siga funcionando con
Node 22.22.0, la versión que exige el DAS, y para que el lockfile no cambie sin
revisión.

## @inquirer

MSW 2.15.0 resuelve por defecto `@inquirer/confirm` 6.4.0, que exige
`^22.22.2 || ^24.15.0 || >=26.0.0`. Con Node 22.22.0 y `engine-strict`, la
instalación falla. Se fijan las versiones compatibles:

| Paquete             | Versión |
| ------------------- | ------- |
| `@inquirer/ansi`    | 2.0.10  |
| `@inquirer/confirm` | 6.3.5   |
| `@inquirer/core`    | 12.0.6  |
| `@inquirer/figures` | 2.0.10  |
| `@inquirer/type`    | 4.2.1   |

No se desactiva `engine-strict` ni se cambia la versión de Node.

## Otras transitivas

Al regenerar el lockfile, estas dependencias se resolvían a versiones más
nuevas que las ya revisadas. Se mantienen las revisadas:

| Paquete             | Fijada  | Se resolvía a |
| ------------------- | ------- | ------------- |
| `@babel/runtime`    | 7.29.13 | 7.29.14       |
| `@types/node`       | 22.20.5 | 26.6.6        |
| `enhanced-resolve`  | 5.26.1  | 5.27.0        |
| `graceful-fs`       | 4.2.11  | 4.2.12        |
| `set-cookie-parser` | 3.2.2   | 3.2.3         |
| `tapable`           | 2.3.3   | 2.3.4         |
| `tldts-core`        | 7.4.20  | 7.5.4         |
| `tldts`             | 7.4.19  | 7.5.4         |
| `undici-types`      | 6.21.0  | 8.9.0         |

`@types/node` y `undici-types` deben corresponder a Node 22; las versiones 26.x
y 8.x describen APIs de otra versión mayor de Node.

## Cuándo quitar un override

1. Quitar la línea en `pnpm-workspace.yaml` y regenerar con
   `pnpm install --lockfile-only`.
2. Revisar en el diff del lockfile cada versión nueva.
3. Ejecutar `pnpm install --frozen-lockfile`, `pnpm audit` y `pnpm verify`.
4. Si una actualización cambia una versión fijada por el DAS, se trata en un PR
   propio, como indica `docs/actualizaciones-pendientes.md`.
