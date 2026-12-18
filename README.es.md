# ARA 1776 — Laboratorio de Remo Erg

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1776 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1776 logo">

> Parciales, cadencia y series del ergómetro — medidos en tu máquina.

Local y privado: corre solo en `127.0.0.1:17760`, solo biblioteca estándar, cero dependencias, sin telemetría, nada sale de tu máquina. La interfaz y esta documentación son trilingües — inglés principal, con portugués y español (selector en la página, preferencia guardada localmente).

## Qué hace

- Parcial por 500 m, potencia en vatios (relación Concept2 W = 2,80·(500/parcial)³) y cadencia por serie.
- Totales de distancia y tiempo, parcial y potencia medios ponderados por distancia.
- Alertas de ritmo cuando la última serie cae o la cadencia sube demasiado.

![ARA 1776 print](assets/print.png)

![ARA 1776 chart](assets/grafico.svg)

## Demo

```console
$ ./bin/ara1776 demo
ARA 1776 — Rowing Erg Lab (demo, fixed offline data)
total_distance: 6000 m
total_time: 23:14.0
avg_split: 1:56.2
avg_watts: 229 W
- Warm-up | 2:06.0 | 175 W | 20 spm
- Piece 1 | 1:49.5 | 267 W | 28 spm
- Piece 2 | 1:51.5 | 252 W | 29 spm
- Cool-down | 2:09.0 | 163 W | 19 spm
```

## Cómo ejecutarlo

```console
./bin/ara1776 serve
./bin/ara1776 analyze exemplo/pecas.json
./bin/ara1776 grafico assets/grafico.svg
```

Luego abre http://127.0.0.1:17760 — inglés por defecto, selector EN/PT/ES en el encabezado.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1776","porta":17760}` · `GET /api/demo` → resultado de la demo · `POST /api/analyze` con el JSON de `exemplo/pecas.json` → tarjetas, filas y códigos de alerta.

## Pruebas

`make check` ejecuta la suite de pruebas (núcleo, API HTTP, diccionarios trilingües de la página y enlaces de los README), verifica `assets/grafico.svg` byte a byte contra el comando `grafico` y corre la demo y el comando principal sobre el archivo de ejemplo.

## Privacidad

Sin cuentas, sin nube, sin peticiones externas. Tu entrada queda en la página/CLI de esta máquina; la única preferencia guardada es el idioma de la interfaz en `localStorage`.

## Límites honestos

Parciales y vatios usan la relación estándar del ergómetro y los tiempos ingresados; el factor de arrastre, la calibración y la velocidad en el agua difieren. Solo orientación de entrenamiento — no es consejo médico; detente y busca un profesional si sientes dolor o mareo.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
