# Diseño de la interfaz de Twitch & Kick Miner

Referencia de los elementos visuales de la interfaz SvelteKit en `web/`. Los
tokens están en `web/src/app.css`; cada componente y página mantiene su CSS en
un bloque `<style>`. Usa los tokens de referencia, nunca colores escritos
directamente.

## Temas

El tema oscuro es el predeterminado (`:root`). El tema claro usa
`:root[data-theme='light']`. La opción `theme` (Ajustes → General) establece
`data-theme` en `<html>`.

| Token | Oscuro | Claro |
|---|---|---|
| `--bg` | `#0d1117` | `#ffffff` |
| `--surface` / `--surface-2` / `--surface-3` | `#161b22` / `#1c2129` / `#262c36` | `#f6f8fa` / `#eaeef2` / `#d0d7de` |
| `--border` / `--border-soft` | `#30363d` / `#21262d` | `#d0d7de` / `#d8dee4` |
| `--text` / `--muted` / `--dim` | `#e6edf3` / `#8b949e` / `#6e7681` | `#1f2328` / `#59636e` / `#6e7781` |
| `--accent` / `--accent-strong` | `#a371f7` / `#8957e5` | `#8250df` / `#6639ba` |

Colores de estado: `--green`, `--amber`, `--red`, `--blue`; cada uno tiene un
tono `-soft` para fondos. Colores de las plataformas: `--twitch` (`#9146ff`) y
`--kick` (`#53fc18`), iguales en ambos temas. `--art-bg` rellena el arte de
juego que aún no se ha cargado. `--t2` y `--t3` son niveles secundarios de texto.

## Tipografía y formas

- Texto general: `--font`, `Inter, system-ui, -apple-system, "Segoe UI", sans-serif`,
  14px / 1.5.
- Números, identificadores, comandos y líneas de registro: `--mono`,
  `"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, monospace`.
- No se cargan fuentes web; ambas pilas usan fuentes instaladas.
- El radio de esquina es `--radius` (8px); las tarjetas de juego usan 10px.
- Los iconos proceden de `Icon.svelte`; las insignias de plataforma, de
  `PlatformMark.svelte`.

## Diseño

- La barra superior mide 52px; el contenedor de contenido tiene un ancho máximo
  de 1160px.
- Puntos de ruptura: 960px (Inicio apila sus columnas), 720px (la barra y las
  páginas Inicio, Juegos, Descubrir, Recompensas y Ajustes pasan a una sola
  columna) y 420px (se compactan la barra y Ajustes).
- Las páginas muestran un `PageHead` (título, marca de tiempo y estado
  opcionales, y acciones en su fragmento) antes de sus secciones.

## Páginas

Rutas bajo `web/src/routes/`:

- `(app)`: Inicio, Juegos (`games/`), Descubrir (`discover/`), Recompensas
  (`rewards/`) y Ajustes (`settings/`), con secciones General, Cuentas,
  Notificaciones, Actualizaciones y Estado, cada una en su propio componente.
  `welcome/` es el asistente de primer inicio (añade una o más cuentas, elige
  juegos; «Empezar a minar» lleva a Inicio), a pantalla completa y sin la barra
  superior. Si un usuario nuevo no tiene cuentas, Inicio lo envía al asistente.
- `(auth)`: Inicio de sesión (`login/`) y configuración inicial (`setup/`): una
  tarjeta centrada con el host debajo, con estilos de `auth.css`. Primero se
  ofrece la contraseña y, si OIDC está habilitado, SSO bajo una opción «o».

## Componentes

En `web/src/lib/components/`:

| Componente | Uso |
|---|---|
| `TopBar` | Marca, enlaces a las páginas, versión e indicador de actualización. |
| `VersionPopover` | Versión actual y notas de la versión; se abre desde la barra superior. |
| `PageHead` | Fila del título de página. |
| `GameCard` | Juego en Inicio: plataforma, progreso, estado y último análisis. |
| `UpNext` | Drops en cola de una cuenta. |
| `BoxArt` | Imagen del juego con marcador de posición, tamaños `lg` y `sm`. |
| `PlatformMark` | Marca de Twitch o Kick, tamaños `md` y `sm`. |
| `Icon` | Iconos SVG integrados, por nombre. |
| `CopyCommand` | Comando con botón para copiar. |
| `AccountFlow` | Añadir una cuenta o volver a iniciar sesión: pegar el token Android de Twitch, usar el código de TV de Twitch o importar `cookies.txt` de Kick. Lo utilizan Ajustes > Cuentas y el asistente inicial. |

## Reglas

- Todo texto visible para el usuario debe pasar por `t()`/`tn()`. Las cadenas del
  servidor (nombres de juegos, títulos de drops, mensajes de registro y notas de
  versión) se muestran como texto; nunca se usa `{@html}`.
- Los textos deben comunicar hechos («Último análisis: hace 41 s»). No añadas
  frases de relleno.
- El estado se indica mediante un color de token y una etiqueta de texto, nunca
  solo con el color.
- Usa únicamente las runas de Svelte 5 (`$state`, `$derived`, `$effect`,
  `$props`).
- Añade cada nuevo elemento básico a `app.css` o a un componente y documéntalo
  después en este archivo.
