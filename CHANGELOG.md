# Changelog

Cambios de factory-template que llegan a las apps con `mise run template:sync`. Formato
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones con
[SemVer](https://semver.org/lang/es/): la mayor cambia cuando una app tiene que adaptar
`app/` o un fichero [C] para seguir compilando. Cada versión lleva **Cómo migrar**: qué
hacer en una app que sincroniza desde la versión anterior. Antes de sincronizar, lee las
versiones nuevas ([runbook](docs/core/runbooks/template-sync.md#antes-de-sincronizar-el-changelog)).

## Sin publicar

## 0.3.0 - 2026-12-01

Lo que pidió la primera app para sus pantallas: componentes de shadcn sin editar core.

### Añadido
- Kit de shadcn en `web/src/core/ui` (variante `base-nova`, sobre `@base-ui/react`):
  `alert-dialog`, `calendar`, `checkbox`, `date-picker`, `dialog`, `dropdown-menu`,
  `popover`, `radio-group`, `select`, `sheet`, `skeleton`, `sonner`, `switch`, `table`, `tabs`,
  `textarea` y `tooltip` (`badge` ya estaba). `date-picker` (Popover + Calendar, en español) es
  propio: el registro solo lo tiene como ejemplo. Dependencias nuevas: `lucide-react`,
  `react-day-picker` y `sonner`.
- Avisos: la ruta raíz monta el único `<Toaster />`; una pantalla llama a `toast()` de `sonner`.
- `web/src/app/ui` [A] y `mise run ui:add <componente>…`: añade componentes de shadcn a la zona
  de la app sin tocar `web/src/core/ui` (`web/scripts/shadcn-app.ts`; detalle y por qué no
  basta con el CLI en `web/README.md`, «Componentes de shadcn»).
- Runbook de sincronización, «PR apilados»: no apilarlos o fusionarlos de abajo arriba con
  `gh pr merge --squash --delete-branch` (y la regla en AGENTS.md, «Proceso»).

### Cómo migrar
- Nada que cambiar en `app/`: sincroniza (`mise run template:sync`) y `mise run ci`.
  `package.json` y `package-lock.json` ([C]) traen las dependencias nuevas; si chocan con las
  de la app, quédate con las dos y ejecuta `npm install` en `web/` antes del commit del merge.
- Si la app montaba su propio `<Toaster />` de sonner, quítalo: ya lo monta core.
- Si copiaste a `web/src/app/` algún componente que ahora está en `web/src/core/ui`, importa
  el de core y borra la copia.

## 0.2.0 - 2026-12-01

Fricciones que encontró la primera app al crear su primer módulo.

### Añadido
- Enganche «tenant creado»: `app.TenantCreatedHook` (`api/app/app.go`), opcional en cada
  módulo de app. `POST /tenants` llama a `OnTenantCreated(ctx, tx, tenantID)` de cada módulo
  que lo implementa, en la misma transacción que crea el tenant y ya dentro de él (RLS con
  alcance tenant, por `db.EnterNewTenant`); si uno falla, no queda ni el tenant ni sus filas.
- `api/app/tests/` [A]: tests de caja negra de los módulos de app contra su `module.go` y la BD
  migrada con core + app (etiqueta `integration`, en `mise run test:integration`). AGENTS.md
  dice dónde va cada tipo de test.
- AGENTS.md, «Añadir un módulo de app»: paso explícito para añadir el módulo a `api/sqlc.yaml`.

### Cambiado
- La foto de permisos de `app_runtime` se parte en dos: `api/tests/db/testdata/runtime_privileges.golden`
  [P] solo con lo que dan las migraciones de core, y `api/app/migrations/runtime_privileges.golden`
  [A], nueva, con lo que añaden las de la app. `TestSchema` compara cada una con su conjunto de
  migraciones (la de core, con una base migrada solo con core) y dice en qué fichero va cada línea
  que falta. Una app ya concede permisos a sus tablas sin editar una ruta de `.template-paths`.
- `specmerge` (`TestRun_Repository`) ya no exige que el contrato unido sea igual a `core.yaml`:
  exige que todas sus rutas, `operationId`, tags y componentes estén en él sin cambios. La
  igualdad exacta solo se pide cuando `app.yaml` no tiene rutas, así que una app con su primer
  endpoint pasa `mise run test`.
- misspell (`api/.golangci.yml`) revisa solo comentarios (`mode: restricted`): los literales
  de cadena tienen datos en el idioma de la app («Comision», «Alimentacion») que misspell leía
  como erratas en inglés.

### Cómo migrar
- **Si añadiste permisos de tablas de la app a `api/tests/db/testdata/runtime_privileges.golden`:**
  en el merge de este sync, quédate con la versión de la plantilla de ese fichero
  (`git checkout --theirs api/tests/db/testdata/runtime_privileges.golden`) y lleva tus líneas a
  `api/app/migrations/runtime_privileges.golden`. `mise run test:integration` (`TestSchema`) dice
  qué línea falta o sobra en cada fichero.
- **Si la app sembraba datos de cada tenant** (en una migración, en el primer acceso o con un
  script): muévelo a `OnTenantCreated` del módulo dueño de esas tablas; escribe con
  `<m>db.New(tx)` y devuelve el error en vez de registrarlo, así un fallo deja sin crear el
  tenant. Los tenants que ya existen no pasan por el enganche: siémbralos una vez con una
  migración de datos.
- **Si la app ignoraba palabras en español para misspell** (`ignore-rules`, `//nolint:misspell`):
  ya no hace falta, misspell solo revisa comentarios; quita esas exclusiones.
- **Tests de integración de la app** que pusiste en `api/tests/` (ruta de core): muévelos a
  `api/app/tests/`.

## 0.1.0 - 2026-11-24

Primera versión de la que nacen apps.

### Añadido
- Monolito modular en Go (`net/http`, pgx, sqlc, goose, `log/slog`) y front en React +
  TypeScript + Vite, con el contrato OpenAPI 3.1 en `api-spec/core.yaml` + `api-spec/app.yaml`
  unidos por `specmerge` ([ADR 0001](docs/core/adr/0001-stack-y-arquitectura.md)).
- Módulos de core `identity` (login con WorkOS, tenants, miembros, invitaciones y MFA por
  rol, [ADR 0002](docs/core/adr/0002-mfa-opcional-por-rol.md) y
  [ADR 0003](docs/core/adr/0003-invariante-owner.md)) y `health`.
- PostgreSQL 18 con RLS forzado por tenant, roles `app_owner` / `app_runtime` y la foto de
  permisos `runtime_privileges.golden`.
- OpenTelemetry y Sentry sin datos personales ([ADR 0004](docs/core/adr/0004-telemetria-y-datos-personales.md)),
  email por SMTP e imagen publicada en GHCR.
- Estructura en zonas `core/` · `app/` · `gen/` con sus reglas de arquitectura
  ([ADR 0005](docs/core/adr/0005-estructura-plataforma-app-gen.md), [estructura](docs/core/estructura.md)).
- Sincronización con las apps ([ADR 0007](docs/core/adr/0007-sincronizacion-con-apps.md)):
  `.template-paths`, `.template-version`, las tareas `template:init`, `template:sync` y
  `template:check` (en `mise run ci` y en el job `template` del CI), `FACTORY_NOTES.md` y el
  [runbook](docs/core/runbooks/template-sync.md).

### Cambiado
- La zona de la plantilla se llama `core` en vez de `platform`
  ([ADR 0006](docs/core/adr/0006-zona-core.md)).
- `api/go.mod` pasa de [P] a [C]: una app puede añadir dependencias de Go.

### Cómo migrar
- **App nueva:** clona la plantilla y ejecuta `mise run template:init`
  ([runbook](docs/core/runbooks/template-sync.md#crear-una-app-nueva)).
- **App nacida antes de 0.1.0** (sin `.template-version`): añade el remoto
  (`git remote add template <url de factory-template>`), escribe en `.template-version` el
  commit de la plantilla del que salió o con el que sincronizó por última vez
  (`git merge-base HEAD template/main`) y después ejecuta `mise run template:sync`.
- **Si la app tenía imports de `platform/`:** en el merge de este sync, cambia
  `chaskicode.dev/saas/platform/...` por `chaskicode.dev/saas/core/...` y `@/platform/...`
  por `@/core/...` en `app/`; las rutas de carpeta las sigue git.
