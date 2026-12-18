<p align="center"><img src="assets/demo.gif" alt="ARA 1420 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1420 logo" width="120"></p>

# ARA 1420 — Space Debris Mapper

**Capas de desechos orbitales, riesgo de colisión y mitigación — mapeados solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1420/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1420 mapea desechos orbitales por capa de altitud: para cada capa calcula el período y la velocidad orbital con las leyes de Kepler, la densidad espacial de objetos rastreados, un índice relativo de riesgo de colisión y cuánto persisten los desechos antes de que el arrastre atmosférico los limpie. Cada capa recibe una nota de mitigación en lenguaje simple.

- Período de Kepler y velocidad circular por capa
- Densidad espacial e índice relativo de riesgo de colisión
- Tiempo de decaimiento natural por banda de altitud
- CLI + API JSON local, demostración determinista sin conexión
- Trilingual interface EN (default) / PT / ES with saved preference

## Interfaz

![ARA 1420](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1420 demo
./bin/ara1420 map exemplo/shells.json
./bin/ara1420 grafico assets/grafico.svg
./bin/ara1420 serve   # http://127.0.0.1:14200
make check
```

## Demostración determinista

```text
ARA 1420 — Space Debris Mapper (demo, 2026-12-18)
- LEO 550 km         550 km  period    95.5 min   7.59 km/s  density   0.07  risk high     years to decades
- LEO 800 km         800 km  period   100.7 min   7.46 km/s  density   0.06  risk high     centuries
- MEO 20200 km     20200 km  period   718.4 min   3.87 km/s  density   0.00  risk low      millennia
- GEO 35786 km     35786 km  period  1435.7 min   3.07 km/s  density   0.00  risk low      effectively permanent
4 shells · 12300 tracked objects · highest risk index 48.2
```

## Ejemplo de entrada

Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Mira [`exemplo/`](exemplo/).

## API local

| Method | Route | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1420","porta":14200}` — comprobación de estado |
| GET | `/api/demo` | datos deterministas de la demostración |
| POST | `/api/map` | calcula desde un objeto JSON (o `{"items":[...]}`) |

## Pruebas

```bash
make check
```

Las pruebas cubren período/velocidad de Kepler contra valores conocidos (GEO ≈ 1436 min), densidad, bandas de riesgo y de vida útil, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README enlazados.

## Privacidad

Todo corre en tu máquina: el servidor escucha solo en `127.0.0.1`, sin telemetría, sin CDN y sin llamadas de red externas. Tus datos nunca salen de la computadora.

## Límites honestos

Explicador, no una herramienta de evaluación de conjunciones: los conteos son los que escribes (los números de la demostración son ilustrativos, no un catálogo en vivo), las órbitas se asumen circulares y el índice de riesgo es relativo — la prevención real usa efemérides rastreadas de operadores y agencias (p. ej. ESA Space Debris Office, 18th SDS de la Fuerza Espacial de EE. UU.).

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
