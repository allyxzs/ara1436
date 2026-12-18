<p align="center"><img src="assets/demo.gif" alt="ARA 1436 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1436 logo" width="120"></p>

# ARA 1436 — Black Hole Visualizer

**Radio de Schwarzschild, esfera de fotones y dilatación del tiempo — siente el borde del disco.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1436/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1436 visualiza un agujero negro sin rotación: radio de Schwarzschild, esfera de fotones, ISCO, temperatura de Hawking, velocidad de escape y dilatación gravitacional del tiempo a una distancia elegida, de masas estelares a M87*.

- accretion disc swirl — dark premium glass dashboard, accent `#f97316`
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo
- Go standard library only, zero dependencies

## Interfaz

![ARA 1436](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1436 demo
./bin/ara1436 calc exemplo/massas.json
./bin/ara1436 grafico assets/grafico.svg
./bin/ara1436 serve   # http://127.0.0.1:14360
make check
```

## Demo determinística

```text
ARA 1436 — Black Hole Visualizer (demo, 2026-12-18)
- stellar black hole   mass 10 Msun  Rs 29.53 km  photon 44.3 km  ISCO 88.6 km  T 6.17e-09 K  dilation@3Rs 0.816
- Sagittarius A*       mass 4.3e+06 Msun  Rs 1.27e+07 km  photon 1.905e+07 km  ISCO 3.81e+07 km  T 1.43e-14 K  dilation@3Rs 0.816
- M87*                 mass 6.5e+09 Msun  Rs 1.92e+10 km  photon 2.88e+10 km  ISCO 5.759e+10 km  T 9.49e-18 K  dilation@3Rs 0.816
3 objects · Schwarzschild model · ISCO at 3 Rs
```

## Entrada de ejemplo

See [`exemplo/`](exemplo/) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1436","porta":14360}` |
| GET | `/api/demo` | demo determinística |
| POST | `/api/blackhole` | cálculo principal |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Solo modelo de Schwarzschild (sin rotación ni carga); los agujeros negros reales giran. Estimaciones educativas, no simulación de investigación.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
