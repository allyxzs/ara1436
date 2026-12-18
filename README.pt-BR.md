<p align="center"><img src="assets/demo.gif" alt="ARA 1436 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1436 logo" width="120"></p>

# ARA 1436 — Black Hole Visualizer

**Raio de Schwarzschild, esfera de fótons e dilatação do tempo — sinta a borda do disco.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1436/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1436 visualiza um buraco negro sem rotação: raio de Schwarzschild, esfera de fótons, ISCO, temperatura de Hawking, velocidade de escape e dilatação gravitacional do tempo a uma distância escolhida, de massas estelares ao M87*.

- accretion disc swirl — dark premium glass dashboard, accent `#f97316`
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo
- Go standard library only, zero dependencies

## Interface

![ARA 1436](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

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

## Entrada de exemplo

See [`exemplo/`](exemplo/) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1436","porta":14360}` |
| GET | `/api/demo` | demo determinística |
| POST | `/api/blackhole` | cálculo principal |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos

Apenas modelo de Schwarzschild (sem rotação nem carga); buracos negros reais giram. Estimativas educacionais, não simulação de pesquisa.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
