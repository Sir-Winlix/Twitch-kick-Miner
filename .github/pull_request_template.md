<!-- Las solicitudes de cambios van a `main` (consulta CONTRIBUTING.md). Deja marcada la opción "Allow edits by maintainers". -->
<!-- Describe brevemente qué cambia esta solicitud y por qué. -->

## Qué

## Por qué

## Lista de comprobación
- [ ] Se completan `go build ./...`, `go vet ./...` y `go test ./...`
- [ ] `gofmt -l .` no muestra archivos pendientes de formato
- [ ] Si hay cambios en la interfaz: se completan `npm --prefix web run check` y `npm --prefix web test`, y los estilos usan los tokens de `docs/DESIGN.md`
- [ ] Las nuevas cadenas visibles para el usuario están en todos los archivos de `internal/i18n/locales/`
- [ ] Se añade una entrada en `docs/CHANGELOG.md`, bajo `[Unreleased]`
- [ ] Si cambió el tiempo de visualización o el reclamo: se verificó con un drop activo
- [ ] No se añadieron secretos ni infraestructura personal
