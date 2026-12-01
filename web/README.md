# web

Frontend React + TypeScript + Vite: TanStack Router (rutas por fichero, con su plugin de
Vite), TanStack Query, shadcn/ui (Base UI) con Tailwind CSS v4, Vitest + Testing Library y
Playwright. Diseño: `docs/core/designs/auth-y-tenancy.md` (secciones 5, 6, 10 y 10.1).

```sh
npm run dev        # :5173; /api y /auth van por el proxy de Vite a la API (:8080)
npm test           # Vitest (mise run web:test, entra en mise run ci)
npm run e2e        # Playwright contra la API local (mise run web:e2e; en CI, el job e2e)
npm run routes     # genera src/gen/routeTree.gen.ts con la CLI de TanStack Router (tsr)
npm run build      # routes, luego tsc -b, luego vite build
npm run generate   # orval + la seguridad por ruta, desde api-spec/openapi.gen.yaml, y luego routes
```

## Core y app

|                | `src/core/`                                                                                                                       | `src/app/`                                                                                                                                                                                             |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Qué es         | Código de la plantilla: shell y layout, login, tenant, MFA, cuenta, manejo de errores, fetcher, componentes de shadcn (`core/ui`) | Lo propio de cada app, incluidos sus componentes de shadcn (`app/ui`)                                                                                                                                  |
| Quién lo edita | La plantilla. Las apps **no** lo tocan                                                                                            | Cada app                                                                                                                                                                                               |
| Hoy            | Lo del paso 8a y, del 8b, miembros, invitaciones, `/invite` y el renombrado del tenant                                            | Una funcionalidad de ejemplo (`features/example/`, con su ruta `routes/example.tsx`), su entrada en la navegación (`registry.ts`), sus textos (`texts.ts`), el tema (`theme.css`) y el logo (`brand/`) |

- **Registro**: `src/app/registry.ts` exporta el nombre de la app, su logo y las entradas
  de la navegación del tenant (con el permiso que las muestra, si lo hay). El core lo
  lee solo en `src/core/app-registry.ts`: es el único fichero de `core` que importa
  `app`, y `src/core/__tests__/architecture.test.ts` lo comprueba (`[core-imports-app]`).
- **Rutas**: las del core están listadas en `src/core/routes.ts` (rutas
  virtuales de TanStack Router, cada una en su fichero). Las de la app son rutas por
  fichero bajo `src/app/routes/` y se montan dentro de `/t/$tenantId`: `example.tsx` es
  `/t/$tenantId/example`, con el layout del tenant (navegación y `GET /tenant` ya
  resueltos). Cada fichero de `src/app/routes/` solo hace `createFileRoute` e importa la
  página de su funcionalidad. `src/gen/routeTree.gen.ts` lo genera la CLI (`npm run routes`,
  también al principio de `npm run build` y al final de `npm run generate`, porque orval vacía
  `src/gen/`) y se commitea; el plugin de Vite lo mantiene al día en
  `npm run dev`. Los dos leen las opciones de `tsr.config.json`. `mise run web:check`
  falla si el commiteado no coincide.
- **Funcionalidades de la app**: cada una en `src/app/features/<f>/`, con el mismo nombre
  que su módulo del backend (`api/app/modules/<f>`): `pages/` (una por pantalla, la que
  importa su ruta de `src/app/routes/`), `components/`, `hooks/` y `__tests__/`, solo las
  carpetas que necesite. Una funcionalidad no importa nada de otra: lo que compartan va en
  `src/app/shared/` (`[feature-boundaries]`, en el mismo test de arquitectura). El ejemplo
  es `features/example/` (`pages/ExamplePage.tsx` y su test).
- **Pantallas del tenant del core**: `/t/$tenantId/members` (`members:read`) e
  `/t/$tenantId/invitations` (`members:invite`) van en la navegación del tenant antes que
  las de la app. Los roles que se pueden asignar u ofrecer salen de `GET /tenant/roles`
  (`can_assign`, `can_offer`), nunca de una lista escrita en el front.
- **Marca**: `src/app/theme.css` (colores, radios y tipografía de shadcn como variables
  CSS; tema neutro por defecto) y `src/app/brand/`. Cambiar de marca es sustituir esos dos
  sitios, sin tocar `core`. `src/core/styles.css` solo conecta esas variables con
  Tailwind.
- **Composición**: `src/router.ts` y `src/main.tsx` (fuera de las dos carpetas) unen la
  core, el árbol de rutas y los estilos, como `main.go` en el backend.

## Componentes de shadcn

Variante `base-nova` (sobre `@base-ui/react`), iconos de `lucide-react`, `cn` del paquete
`cn`. Hay dos zonas:

- **`src/core/ui`** [P], el kit que cualquier app necesita: `alert`, `alert-dialog`, `badge`,
  `button`, `calendar`, `card`, `checkbox`, `date-picker`, `dialog`, `dropdown-menu`,
  `input`, `label`, `popover`, `radio-group`, `select`, `separator`, `sheet`, `skeleton`,
  `sonner` (toasts), `switch`, `table`, `tabs`, `textarea` y `tooltip`. Se añaden en
  factory-template con `npx shadcn@4.23.0 add <x>` desde `web/` (`components.json` apunta
  aquí) y llegan a las apps con `template:sync`. Diferencias con el registro, comentadas en
  cada fichero: `calendar` define sus subcomponentes a nivel de módulo (Biome),
  `date-picker` es el ejemplo de shadcn (Popover + Calendar) en español, sin `date-fns`, y
  `sonner` no usa `next-themes` (no hay modo oscuro: el tema llega por props). El único
  `<Toaster />` lo monta la ruta raíz (`core/routes/root.tsx`): una pantalla muestra un
  aviso con `toast()` de `sonner` y nunca monta otro. Los textos, en `core/texts.ts` (`ui`).
- **`src/app/ui`** [A], lo que una app necesita además:

  ```sh
  mise run ui:add <componente>…     # desde la raíz; p. ej. mise run ui:add pagination
  ```

  No con `npx shadcn add` a secas, que escribiría en `src/core/ui`. El CLI solo lee
  `./components.json` (sin flag ni variable para otro); `--cwd src/app` con un
  `components.json` propio no sirve porque el CLI exige un `package.json` en ese directorio
  y, sin él, arranca `init`. Así que `ui:add` (`scripts/shadcn-app.ts`) ejecuta
  `shadcn add --path src/app/ui`, que escribe ahí el componente **y** sus dependencias del
  registro con los alias de core, y después borra las copias de lo que core ya tiene (un
  solo `Button`, el de core), cambia a `@/app/ui/<x>` los imports de lo que solo está en la
  app, no sobrescribe lo que ya había en `src/app/ui` y falla si el CLI tocó `src/core`
  (algunos componentes añaden variables CSS a `styles.css`: van a `src/app/theme.css`).
  Formatea con Biome; lo que siga marcando (a11y del código del registro) se corrige en el
  componente antes del commit. `--dry-run` del CLI no sirve para previsualizarlo: ignora
  `--path` y enseña rutas de `src/core/ui`. Si un componente de la app sirve a cualquier
  app, se sube a `src/core/ui` en factory-template (`FACTORY_NOTES.md`, «Candidatos a
  subir al core») y se borra de la app al sincronizar.

## Reglas del front

- **Sin `fetch` a mano**: toda llamada usa los hooks o funciones de `src/gen/api.ts`
  (orval, cliente react-query), y los tipos salen de ahí. No hay librería de formularios
  ni de validación.
- `src/gen/` no se edita: lo genera `npm run generate` (`mise run generate`) desde el
  contrato unido, `api-spec/openapi.gen.yaml` (`core.yaml` + `app.yaml`; ejecuta
  `mise run generate`, no `npm run generate` solo, para que la unión esté al día). `api.ts` es orval; `routeSecurity.ts`, `scripts/gen-route-security.ts`, que lee
  el `security` de cada operación como lo hace `routegen` en la API.
- **El fetcher** (`core/api/fetcher.ts`, mutator de orval) antepone
  `VITE_API_BASE_URL`, envía la cookie (`credentials: "include"`), pone `X-Tenant-ID` con el
  `$tenantId` de la ruta activa **solo** en las operaciones cuyo contrato exige tenant y
  convierte toda respuesta no 2xx en un `ApiError` con el `code` del Problem Details
  (RFC 9457).
- **Errores en un solo sitio** (`core/errors/handle.ts`), conectado a la caché de
  TanStack Query (`core/api/query-client.ts`). Ningún componente decide estos casos:

  | Respuesta                          | Qué hace el core                                                 |
  | ---------------------------------- | ---------------------------------------------------------------- |
  | `401`                              | `/login?return_to=<ruta actual>`, nunca con el fragmento         |
  | `403 auth.mfa_required`            | `/account/mfa/verify` (challenge + código) y vuelta a la ruta    |
  | `403 auth.mfa_enrollment_required` | `/account/mfa/enroll` y vuelta a la ruta                         |
  | `403 auth.tenant_forbidden`        | `/tenants` con aviso; si era el último tenant usado, se olvida   |
  | `429`                              | Aviso con la espera de `Retry-After`, si viene                   |
  | Verificación de MFA correcta       | La sesión se sustituye (cookie nueva): se invalida toda la caché |

  El resto de errores los muestra la pantalla con `ErrorText` / `errorMessage`, que da el
  texto por `code` y no muestra nada para los casos de la tabla.
- **Invitaciones** (`/invite#token=…`, diseño 5.6.3): `src/router.ts` llama a
  `captureInviteToken` antes de crear el router. En `/invite` guarda el token en
  `sessionStorage` y quita el fragmento con `history.replaceState`, así que ni el router,
  ni el historial ni ningún `return_to` lo ven. Sin sesión, `GET /me` da `401` y el manejo
  de errores lleva a `/login?return_to=/invite`; al volver, el token sale de
  `sessionStorage` (pase lo que pase) y va a `POST /invitations/accept`. `index.html` pone
  `Referrer-Policy: no-referrer` para toda la app; en producción lo pone también el
  hosting como cabecera (`docs/core/runbooks/deploy.md`).
- **Errores a Sentry** (`core/telemetry/sentry.ts`, ADR 0004): solo con
  `VITE_SENTRY_DSN`, iniciado en `src/router.ts` después de capturar el token de
  `/invite`. Sin Session Replay, sin tracing ni `traceparent` hacia la API, y `beforeSend`
  quita usuario, cabeceras, cookies, cuerpo, query string, fragmento y migas. Un error de
  render o de ruta muestra la pantalla genérica (`CoreErrorBoundary`,
  `RouteErrorScreen`), nunca el error.
- **Listas por cursor** (miembros, invitaciones): `useCursorPages` con la clave generada de
  la operación, para que la caché siga separada por tenant y se invalide con ella.
- **El tenant vive en la URL** (`/t/$tenantId/…`, diseño 10.1): nada de tenant en estado
  global ni en `localStorage`, salvo el último usado, solo para redirigir desde `/`. La
  caché de Query separa los datos de cada tenant (`tenantScopedHash`).
- **Permisos**: ocultar acciones según `GET /tenant` (`can(tenant, permiso)`) es solo UX;
  el servidor decide.
- **Textos** en español, en `core/texts.ts` (los de la app, en `app/texts.ts`). Sin i18n
  todavía.
- El secret y el URI de un alta de MFA no se guardan en ningún almacenamiento ni se
  registran: solo viven en el estado del componente mientras se muestra el QR.
- Biome (lint y formato) y `tsc -b` estrictos. Las versiones de `package.json` van fijadas
  exactas, sin `^`.

## Tests

- **Unitarios** (`src/**/__tests__/**/*.test.ts(x)`, Vitest + Testing Library, jsdom): los de
  el core en `src/core/__tests__/`, con las subcarpetas del código que prueban; los
  de una funcionalidad, en su `__tests__/`; siempre con imports `@/`. Cubren el manejo de errores
  por código (incluidos todos los de miembros e invitaciones), `X-Tenant-ID` según el
  contrato, último tenant, caché por tenant, verificación de MFA, el flujo de `/invite`
  (fragmento quitado antes de crear el router, token nunca en `return_to` ni en la URL,
  `sessionStorage` vacío tras aceptar o fallar) y las reglas de arquitectura (`[core-imports-app]` y `[feature-boundaries]`). Usan `tsconfig.test.json`, que añade los tipos de Node
  sin dárselos al código del navegador.
- **Playwright**: los recorridos del core en `e2e/` y los de la app en `e2e/app/`
  (con los mismos `e2e/db.ts` y `e2e/fixtures.ts`), contra la API real local: Postgres arrancado y migrado
  (`mise run up && mise run migrate`) y la API en marcha (`mise run dev`); Playwright arranca
  Vite si no está. Las sesiones se siembran por SQL como en `docs/core/runbooks/auth.md`, sin
  AuthKit (`e2e/db.ts`), y se borran al acabar. Los flujos de MFA usan respuestas simuladas
  (`page.route`): no hay fake de WorkOS en el backend. Las capturas quedan en
  `e2e-screenshots/` (no se commitean). El token de una invitación creada desde la pantalla
  solo llega al log de desarrollo, así que el test lo sustituye por uno conocido
  (`knownInviteToken`).
- En CI, el job `e2e` hace lo mismo con Postgres como servicio y la API con una
  `WORKOS_API_KEY` ficticia (el arranque solo comprueba que existe; nada del recorrido
  llama a WorkOS), y sube capturas y trazas como artefactos (`docs/core/runbooks/ci.md`).
