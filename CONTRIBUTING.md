# Cómo contribuir a Twitch & Kick Miner

Se agradecen los informes de errores, las correcciones y las nuevas funciones.
Comparte los errores y las ideas en los [issues de GitHub](https://github.com/Sir-Winlix/Twitch-kick-Miner/issues).

## Ramas

| Rama | Contenido |
|---|---|
| `main` | Rama predeterminada. Las solicitudes de cambios deben dirigirse aquí; las versiones se publican desde etiquetas `v*`. |
| `next` | Rama de integración heredada del proyecto original; úsala solo si un mantenedor la solicita. |
| `hotfix/X.Y.Z` | Corrección urgente para una versión publicada, creada desde su etiqueta. Solo para mantenedores. |

Las versiones se publican desde `main` mediante etiquetas `v*`. Una corrección
urgente se crea desde la etiqueta afectada y luego se integra en `main`.

## Solicitudes de cambios

- Ábrela contra `main` y deja marcada la opción «Allow edits by maintainers».
- Incluye un solo cambio por solicitud y pruebas que demuestren su
  comportamiento.
- Añade una entrada en `docs/CHANGELOG.md`, dentro de `## [Unreleased]`.
- Ejecuta las comprobaciones de la lista de la plantilla antes de subir los
  cambios.
- Si te ayudó un agente de IA, indícalo. [AGENTS.md](AGENTS.md) contiene las
  reglas del repositorio; la mayoría de los agentes de programación las leen
  automáticamente.

## Revisión e integración

- Los comentarios contienen las observaciones de la revisión. Un mantenedor
  puede subir a tu rama un commit con ajustes pequeños (conflictos, pruebas o
  una entrada del registro de cambios). Tus commits conservarán tu autoría.
- Las solicitudes integradas se incluirán en la próxima versión. Los cambios
  que afecten a la atribución del tiempo de visualización o al reclamo de drops
  deben confirmarse con un drop activo antes de publicarse.
- Después de integrar la solicitud, no vuelvas a subir cambios a esa rama.
  Cualquier cambio posterior debe enviarse en una nueva solicitud.

## Desarrollo

Los comandos para compilar, probar y ejecutar el proyecto están en
[AGENTS.md](AGENTS.md), en las secciones «Compilar, probar y dar formato» y
«Ejecución local», y en la sección [Desarrollo](README.md#desarrollo) del
README.
