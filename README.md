# ARA 1776 — Rowing Erg Lab

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1776 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1776 logo">

> Erg splits, stroke rate and pieces — measured on your machine.

Local and private: it runs only on `127.0.0.1:17760`, standard library only, zero dependencies, no telemetry, nothing leaves your machine. The interface and this documentation are trilingual — English first, with Portuguese and Spanish (selector in the page, preference saved locally).

## What it does

- Per-piece split per 500 m, power in watts (Concept2 relation W = 2.80·(500/split)³) and stroke rate.
- Totals for distance and time, distance-weighted average split and power.
- Pacing warnings when the last piece fades or the rate runs very high.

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

## Run it

```console
./bin/ara1776 serve
./bin/ara1776 analyze exemplo/pecas.json
./bin/ara1776 grafico assets/grafico.svg
```

Then open http://127.0.0.1:17760 — English by default, EN/PT/ES selector in the header.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1776","porta":17760}` · `GET /api/demo` → demo result · `POST /api/analyze` with the JSON shape from `exemplo/pecas.json` → cards, rows and warning codes.

## Tests

`make check` runs the test suite (core math, HTTP API, trilingual page dictionaries and README links), verifies `assets/grafico.svg` byte-for-byte against the `grafico` command, and runs the demo plus the main command on the example file.

## Privacy

No accounts, no cloud, no external requests. Your input stays in the page/CLI on this machine; the only stored preference is the interface language in `localStorage`.

## Honest limits

Splits and watts use the standard erg relation and your entered times; drag factor, calibration and on-water speed differ. Training guidance only — not medical advice; stop and seek professional help if you feel pain or dizziness.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
