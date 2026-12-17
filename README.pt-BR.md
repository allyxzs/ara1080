<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1080" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1080" width="120"></p>

# ARA 1080 — Monitor de Prédios

**Água, energia e elevador por andar — limiares, alertas e score de saúde do prédio, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1080/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1080 acompanha indicadores do prédio a partir de leituras que você fornece, por andar e por sistema: pressão da água (kPa), carga de energia (% da capacidade do circuito) e tempo de espera do elevador (segundos). Cada sistema tem limiares próprios, cada leitura é classificada ok / atenção / crítico, e o agente calcula um score de saúde do prédio — `100 × (ok + 0,5 × atenção) / total` — além de painel de alertas ordenado por severidade e resumo por sistema (média, contagens ok/atenção/crítico, pior estado).

Limiares: água — atenção < 150 ou > 450 kPa, crítico < 100 ou > 500 kPa · energia — atenção ≥ 75%, crítico ≥ 90% · espera do elevador — atenção ≥ 60 s, crítico ≥ 120 s.

- Herói em torre esquemática: uma linha por andar, uma célula por sistema, colorida por estado (lima / âmbar / vermelho)
- Painel de alertas e cartões de resumo por sistema, score de saúde em número grande
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1080](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1080 demo                 # adicione --lang pt ou --lang es
./bin/ara1080 monitor exemplo/leituras.json
./bin/ara1080 grafico assets/grafico.svg
./bin/ara1080 serve   # http://127.0.0.1:10800
make check
```

## Demo determinística

```text
ARA 1080 — Monitor de Prédios (demo, 2026-12-17) · Aurora Tower
saúde 86.1/100 · 12 andares · 36 leituras · ok 29 · atenção 4 · crítico 3
alertas:
- andar 9   água          92 kPa crítico
- andar 7   energia       93 %   crítico
- andar 4   elevador     135 s   crítico
- andar 12  energia       78 %   atenção
- andar 11  água         138 kPa atenção
- andar 5   energia       81 %   atenção
- andar 2   elevador      74 s   atenção
sistemas:
- água      avg   262.8 kPa ok 10 · atenção 1 · crítico 1
- energia   avg    60.7 %   ok 9 · atenção 2 · crítico 1
- elevador  avg    46.4 s   ok 10 · atenção 1 · crítico 1
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Formato: `{"building":"...","readings":[{"floor":1,"system":"water|power|elevator","value":280}]}`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1080","porta":10800}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/monitor` | analisa `{"building":"...","readings":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:10800`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um organizador local das leituras que você fornece, com limiares ilustrativos — não são sensores calibrados nem um sistema de gestão predial. **Não** substitui síndico, vistoria de engenharia ou manutenção profissional, e não detecta falhas que você não medir. Para problemas reais de água, elétrica ou elevador, chame profissionais qualificados.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
