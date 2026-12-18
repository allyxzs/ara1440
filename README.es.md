# ARA 1440 — Supernova Watch

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Registro de observación de supernovas y transitorios con análisis de la forma de la curva de luz.

La interfaz web es totalmente trilingüe (EN por defecto, PT, ES), con selector visible y preferencia guardada.

## Qué hace

- Alimenta un registro de observación en JSON (día, magnitud, banda); recibe magnitud/día máximo y tasas de subida y caída por mínimos cuadrados.
- Heurística de forma: aún subiendo, caída rápida, caída moderada, meseta o rebrillo.
- Interfaz con gráfico de pico de la curva de luz, registro JSON editable y tabla de observaciones.

![print](assets/print.png)

## Demo (determinista, sin conexión)

```console
$ ./bin/ara1440 demo
Supernova Watch — demo (2026-12-18)
  SN 2026demo (fictional): 13 points over 60 days
  peak 13.2 mag at day 12 · rise -0.479 mag/day · decline 0.093 mag/day
  shape: fast-declining · latest 17.6 mag
```

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

Go 1.22+, standard library only. El lanzador compila el binario en la primera ejecución.

```console
./bin/ara1440 demo
./bin/ara1440 log exemplo/registro.json
./bin/ara1440 grafico assets/grafico.svg
./bin/ara1440 serve        # http://127.0.0.1:14400
make check
```

## API local

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1440","porta":14400}` |
| `GET /api/demo` | registro ficticio de la demo + informe |
| `POST /api/analyze` | `{name, observations:[{day,mag,band}]}` → informe |

## Pruebas

La cobertura trilingüe está probada: la página servida trae los diccionarios EN/PT/ES con las mismas claves, y los tres README existen y se enlazan.

```console
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:14400`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias.

## Límites honestos

- La clase de forma es una heurística de la curva de luz, no una clasificación espectroscópica.
- Reporta transitorios candidatos a los sondeos oficiales (p. ej. TNS); esta herramienta no envía nada.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
