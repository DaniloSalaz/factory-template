# src/app/ui [A]

Componentes de shadcn propios de esta app: los que no están en `src/core/ui` (que llega de la
plantilla y no se edita). Se añaden con:

```sh
mise run ui:add <componente>…     # p. ej. mise run ui:add pagination
```

No con `npx shadcn add` a secas: `components.json` es de core y lo escribiría en
`src/core/ui`. `ui:add` (`web/scripts/shadcn-app.ts`) no copia lo que core ya tiene (el
`button` de una paginación se importa de `@/core/ui/button`), apunta a `@/app/ui/<x>` lo que
solo está aquí y avisa si el CLI tocó `src/core` (variables CSS: van a `src/app/theme.css`).
Lo que Biome aún marque en el código del registro se corrige aquí antes del commit. Detalle,
en `web/README.md` («Componentes de shadcn»).
