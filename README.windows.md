# Twitch & Kick Miner para Windows

## Inicio rapido

1. Descomprime el ZIP.
2. Ejecuta `Twitch-Kick-Miner.exe`.
3. Si Docker Desktop no esta instalado, acepta la instalacion del sistema.
4. Reinicia Windows si Docker lo solicita.
5. Abre de nuevo el ejecutable.

El lanzador descarga automaticamente la ultima version, inicia los contenedores,
abre la aplicacion en `http://127.0.0.1:8080` y conserva los datos en Docker.

Al iniciarse, tambien abre directamente la pestaña **Descubrir**. El minero
escanea las campañas activas y próximas de Twitch y Kick al arrancar y después
cada 15 minutos, separando las campañas en curso de las próximas.

## Requisitos

- Windows 10/11 de 64 bits.
- Docker Desktop con el motor Linux activo.
- Conexion a Internet.
- Al menos 4 GB de RAM disponibles para los sidecars de Kick.

## Datos

Los datos se guardan en el volumen Docker `twitch_kick_miner_data`.
El ejecutable y el ZIP de GitHub no incluyen tus sesiones, cookies ni datos
personales. Estos datos permanecen en el volumen Docker local y no se suben al
repositorio ni a la publicación. Para hacer copia de seguridad, guarda juntos
`miner.db` y `master.key`; consulta el apartado de copia de seguridad en
[configuration.es.md](docs/translations/configuration.es.md).

## Detener

Pulsa **Detener** en el lanzador. El boton detiene los contenedores, pero no
desinstala Docker Desktop ni elimina el volumen de datos.

## Codigo base y licencia

Este proyecto deriva de `grubdrops/grubdrops` y se distribuye bajo AGPL-3.0.
Twitch y Kick pueden cambiar sus plataformas o reglas; usa el programa solo
con tus cuentas y dentro de los terminos de cada plataforma.
