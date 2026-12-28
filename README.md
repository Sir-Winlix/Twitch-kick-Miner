<p align="center">
  <img src="assets/img/twitch-kick-miner.svg" width="160" alt="Twitch & Kick Miner">
</p>

<p align="center"><sub><a href="https://github.com/grubdrops/grubdrops/blob/next/README.md">English</a> · <a href="docs/translations/README.zh-CN.md">简体中文</a> · <strong>Español</strong></sub></p>

<h3 align="center">Twitch & Kick Miner: minero autoalojado de drops de Twitch y Kick.</h3>

## Versión portátil para Windows

La versión portátil para Windows instala y administra Docker Desktop, inicia
los contenedores y abre automáticamente la interfaz web. Descarga el ZIP desde
[Releases](https://github.com/Sir-Winlix/Twitch-kick-Miner/releases), descomprímelo
y ejecuta `Twitch-Kick-Miner.exe`. Consulta [README.windows.md](README.windows.md)
para conocer los requisitos y su funcionamiento. La aplicación abre
**Descubrir** al inicio y actualiza automáticamente las campañas activas y
próximas cada 15 minutos. El lanzador necesita Docker Desktop; no es una
aplicación independiente.

<p align="center">
  <a href="https://github.com/Sir-Winlix/Twitch-kick-Miner/releases"><img alt="Última versión" src="https://img.shields.io/github/v/release/Sir-Winlix/Twitch-kick-Miner?label=release&color=2c2c2c&logo=github"></a>
  <a href="https://github.com/users/Sir-Winlix/packages/container/package/twitch-kick-miner"><img alt="Imagen de ghcr.io" src="https://img.shields.io/badge/ghcr.io-twitch--kick--miner-2496ED?logo=github"></a>
  <img alt="Twitch" src="https://img.shields.io/badge/Twitch-drops-9146FF?logo=twitch&logoColor=white">
  <img alt="Kick" src="https://img.shields.io/badge/Kick-drops-53FC18?logo=kick&logoColor=black">
  <img alt="Licencia" src="https://img.shields.io/badge/license-AGPL--3.0-blue">
  <a href="https://ko-fi.com/ttik3r"><img alt="Apoyar en Ko-fi" src="https://img.shields.io/badge/Ko--fi-support-FF5E5B?logo=kofi&logoColor=white"></a>
</p>

<p align="center">
  <img src="docs/screenshots/home.png" width="900" alt="Twitch & Kick Miner: qué está minando cada cuenta y su cola A continuación">
</p>

Twitch & Kick Miner supervisa los streams de Twitch y Kick de los juegos que
elijas, acumula tiempo de visualización y reclama los drops, todo en varias
cuentas a la vez. Se ejecuta en un contenedor Docker con una interfaz web y
guarda todos los datos en un único archivo SQLite.

## Funciones

- **Twitch y Kick, varias cuentas.** Todas las cuentas minan en paralelo y puedes verlas en Inicio.
- **Descubrir.** Consulta todas las campañas activas y próximas de ambas plataformas. Añade un juego con un clic u ocúltalo.
- **Listas de juegos.** Ordena los juegos por prioridad. Crea listas con nombre, selecciona cuál mina cada cuenta y omite juegos por cuenta.
- **A continuación.** Cada cuenta tiene su propia cola reordenable y la opción «Minar siguiente». Se omiten los drops que no puedan completarse antes de que termine la campaña.
- **Reclamo automático.** Los drops se reclaman al completarse y una revisión diaria recoge los que hayan quedado pendientes. Si un drop requiere vincular una cuenta del editor, espera en «Falta vincular» hasta que la vincules.
- **Puntos del canal.** Cada cuenta puede minar solo drops, drops y puntos, o solo puntos. Las cuentas de Twitch reclaman el cofre de bonificación y la página Puntos muestra los saldos de Twitch y Kick.
- **Funciones adicionales de Twitch.** Sigue raids, mantén rachas de visualización, mira un segundo canal para obtener puntos y recoge códigos de recompensa.
- **Horario de descanso.** Pausa todas las cuentas cada noche durante el intervalo que elijas, según tu zona horaria.
- **Notificaciones e inicio de sesión.** Recibe avisos mediante Discord, Telegram, WhatsApp, ntfy o webhook JSON, un resumen diario y configura el inicio de sesión único OIDC opcional. Incluye un asistente de configuración inicial.
- **Recompensa diaria de Kick (experimental y desactivada por defecto).** Kick podría bloquear las cuentas que automaticen esta acción; actívala bajo tu propia responsabilidad.

## Inicio rápido

```yaml
# compose.yml
services:
  miner:
    image: ghcr.io/sir-winlix/twitch-kick-miner:latest
    restart: unless-stopped
    ports: ["8080:8080"]
    environment:
      GRUB_SECURE_COOKIES: "0"   # Usa 1 si accedes mediante HTTPS
      TZ: Europe/London
    volumes:
      - ./data:/data
      - /var/run/docker.sock:/var/run/docker.sock   # Solo para Kick
```

```bash
mkdir -p data && sudo chown 65532:65532 data
docker compose up -d
```

Abre http://localhost:8080 y crea las credenciales de administrador. Después,
un asistente te guiará para añadir una cuenta y elegir los juegos.

- En el primer inicio, el minero crea `data/master.key`. Esta clave cifra las sesiones guardadas, así que consérvala junto a `miner.db`.
- El contenedor se ejecuta con el UID 65532, por lo que ese usuario debe tener permiso de escritura en `./data`.
- `GRUB_SECURE_COOKIES` debe coincidir con el modo de acceso a la interfaz: `0` para HTTP sin cifrar y `1` para HTTPS. Si no coincide, aparecerá el error «Invalid CSRF token».
- El socket de Docker solo es necesario para Kick, ya que permite iniciar un contenedor auxiliar de Chrome por cada cuenta. Si solo minas en Twitch, puedes quitar ese montaje.

Las imágenes están disponibles para `amd64` y `arm64`. En `arm64`, cada contenedor auxiliar de Kick necesita alrededor de 4 GB de RAM.

## Añadir cuentas

Abre **Ajustes > Cuentas** o utiliza el asistente de configuración inicial.

- **Twitch, inicio de sesión de Android (recomendado).** Inicia sesión en Twitch en la pestaña que abre la aplicación. Al finalizar, verás una URL similar a `https://www.twitch.tv/#access_token=XXX&scope=&token_type=bearer`. Pega la URL completa en la aplicación. Para mostrar las campañas de Twitch en Descubrir se necesita una sesión iniciada mediante Android.
- **Twitch, código de TV.** Abre el enlace indicado e introduce el código.
- **Kick.** Exporta las cookies de kick.com en formato Netscape con [Get cookies.txt LOCALLY](https://chromewebstore.google.com/detail/get-cookiestxt-locally/cclelndahbckbenkjhflpdbgdldlbecc) (Chrome, Edge o Brave) o [cookies.txt](https://addons.mozilla.org/en-US/firefox/addon/cookies-txt/) (Firefox). Después, carga o pega el archivo. Vuelve a exportarlo cuando caduque la sesión.

## Configuración

No es obligatorio configurar ninguna variable. [Guía de configuración](docs/translations/configuration.es.md)
describe todas las variables, cómo guardar la clave maestra fuera de `./data` y
cómo configurar el inicio de sesión único (OIDC), incluido el modo de acceso
exclusivo mediante SSO y cómo recuperar el acceso si este falla.

## Cómo funciona

- **Twitch** funciona mediante HTTP directamente, sin navegador: utiliza GraphQL para consultar campañas y reclamar drops, y envía una señal de visualización cada minuto.
- **Kick** busca y reclama drops mediante HTTP. El tiempo de visualización se registra primero por WebSocket y, si deja de funcionar, se recurre al contenedor auxiliar de Chrome.
- **Cada cuenta** tiene un proceso independiente. Mina el drop de mayor prioridad en el que pueda avanzar, lo reclama y pasa al siguiente.

## Capturas de pantalla

<p align="center">
  <img src="docs/screenshots/discover.png" width="49%" alt="Descubrir: campañas activas de Twitch y Kick agrupadas por juego, con opciones para añadir u ocultar">
  <img src="docs/screenshots/games.png" width="49%" alt="Juegos: juegos ordenados por prioridad, listas con nombre y juegos omitidos por cuenta">
</p>
<p align="center">
  <img src="docs/screenshots/rewards.png" width="49%" alt="Inventario: drops en curso por cuenta y la cola A continuación">
  <img src="docs/screenshots/points.png" width="49%" alt="Puntos: modo de puntos de cada cuenta, canales de visualización y saldos">
</p>

## Ayuda y soporte

Comunica errores y comparte ideas en los [issues de GitHub](https://github.com/Sir-Winlix/Twitch-kick-Miner/issues).
Si Twitch & Kick Miner te ahorra tiempo y quieres mostrar tu agradecimiento,
puedes dejar una propina en [Ko-fi](https://ko-fi.com/ttik3r). Es opcional y
el programa seguirá siendo gratuito.

## Desarrollo

Las solicitudes de cambios (pull requests) deben dirigirse a la rama `main`;
consulta [CONTRIBUTING.md](CONTRIBUTING.md).

```bash
npm --prefix web ci && npm --prefix web run build   # Genera la SPA en internal/web/dist
web/scripts/dev-miner.sh                            # minero con una base temporal; muestra GRUB_DEV_DIR
GRUB_DEV_DIR=<dir> web/scripts/dev-seed.sh          # administrador, juegos de ejemplo y cuentas
GRUB_DEV_API=http://127.0.0.1:18080 npm --prefix web run dev
```

## Créditos, licencia y uso

Este proyecto parte de [GrubDrops](https://github.com/grubdrops/grubdrops) y
se apoya en el trabajo de [DevilXD/TwitchDropsMiner](https://github.com/DevilXD/TwitchDropsMiner)
y [HyperBeats/KickDropsMiner](https://github.com/HyperBeats/KickDropsMiner)
sobre los drops de Twitch y Kick. Se distribuye bajo la licencia
[GNU AGPL v3.0](LICENSE). Si modificas este proyecto y compartes la versión
modificada, o lo ofreces como servicio a otras personas, debes publicar el
código fuente completo bajo la misma licencia. Las versiones de GrubDrops
hasta la v2.4.0 se publicaron bajo MIT ([LICENSE.MIT](LICENSE.MIT)).

Úsalo con tus propias cuentas y respetando las condiciones de cada plataforma.
Su uso es bajo tu propia responsabilidad.

<sub>Consulta el <a href="docs/CHANGELOG.md">registro de cambios</a> y las <a href="docs/DESIGN.md">notas de diseño</a>.</sub>
