<p align="center"><img src="assets/demo.gif" alt="ARA 1420 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1420 logo" width="120"></p>

# ARA 1420 — Space Debris Mapper

**Casca de detritos orbitais, risco de colisão e mitigação — mapeados só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1420/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1420 mapeia detritos orbitais por casca de altitude: para cada casca calcula período e velocidade orbital pelas leis de Kepler, a densidade espacial de objetos rastreados, um índice relativo de risco de colisão e por quanto tempo os detritos persistem antes de o arrasto atmosférico limpar. Cada casca recebe uma nota de mitigação em linguagem simples.

- Período de Kepler e velocidade circular por casca
- Densidade espacial e índice relativo de risco de colisão
- Tempo de decaimento natural por faixa de altitude
- CLI + API JSON local, demonstração determinística offline
- Trilingual interface EN (default) / PT / ES with saved preference

## Interface

![ARA 1420](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1420 demo
./bin/ara1420 map exemplo/shells.json
./bin/ara1420 grafico assets/grafico.svg
./bin/ara1420 serve   # http://127.0.0.1:14200
make check
```

## Demonstração determinística

```text
ARA 1420 — Space Debris Mapper (demo, 2026-12-18)
- LEO 550 km         550 km  period    95.5 min   7.59 km/s  density   0.07  risk high     years to decades
- LEO 800 km         800 km  period   100.7 min   7.46 km/s  density   0.06  risk high     centuries
- MEO 20200 km     20200 km  period   718.4 min   3.87 km/s  density   0.00  risk low      millennia
- GEO 35786 km     35786 km  period  1435.7 min   3.07 km/s  density   0.00  risk low      effectively permanent
4 shells · 12300 tracked objects · highest risk index 48.2
```

## Exemplo de entrada

Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Veja [`exemplo/`](exemplo/).

## API local

| Method | Route | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1420","porta":14200}` — verificação de saúde |
| GET | `/api/demo` | dados determinísticos da demonstração |
| POST | `/api/map` | calcula a partir de um objeto JSON (ou `{"items":[...]}`) |

## Testes

```bash
make check
```

Os testes cobrem período/velocidade de Kepler contra valores conhecidos (GEO ≈ 1436 min), densidade, faixas de risco e de vida útil, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs linkados.

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, sem telemetria, sem CDN e sem chamada de rede externa. Suas entradas nunca saem do computador.

## Limites honestos

Explicador, não uma ferramenta de avaliação de conjunções: as contagens são as que você digita (os números da demonstração são ilustrativos, não um catálogo ao vivo), as órbitas são assumidas circulares e o índice de risco é relativo — a prevenção real de colisões usa efemérides rastreadas de operadores e agências (ex.: ESA Space Debris Office, 18th SDS da Força Espacial dos EUA).

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
