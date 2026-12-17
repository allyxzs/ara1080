<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1080" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1080" width="120"></p>

# ARA 1080 — Monitor de Edificios

**Agua, energía y ascensor por planta — umbrales, alertas y puntuación de salud del edificio, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1080/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1080 sigue indicadores del edificio a partir de lecturas que aportas, por planta y por sistema: presión del agua (kPa), carga de energía (% de la capacidad del circuito) y tiempo de espera del ascensor (segundos). Cada sistema tiene umbrales propios, cada lectura se clasifica ok / atención / crítico, y el agente calcula una puntuación de salud del edificio — `100 × (ok + 0,5 × atención) / total` — además de un panel de alertas ordenado por gravedad y un resumen por sistema (media, conteos ok/atención/crítico, peor estado).

Umbrales: agua — atención < 150 o > 450 kPa, crítico < 100 o > 500 kPa · energía — atención ≥ 75%, crítico ≥ 90% · espera del ascensor — atención ≥ 60 s, crítico ≥ 120 s.

- Héroe en torre esquemática: una fila por planta, una celda por sistema, coloreada por estado (lima / ámbar / rojo)
- Panel de alertas y tarjetas de resumen por sistema, puntuación de salud en número grande
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1080](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1080 demo                 # añade --lang pt o --lang es
./bin/ara1080 monitor exemplo/leituras.json
./bin/ara1080 grafico assets/grafico.svg
./bin/ara1080 serve   # http://127.0.0.1:10800
make check
```

## Demo determinista

```text
ARA 1080 — Monitor de Edificios (demo, 2026-12-17) · Aurora Tower
salud 86.1/100 · 12 plantas · 36 lecturas · ok 29 · atención 4 · crítico 3
alertas:
- planta 9   agua          92 kPa crítico
- planta 7   energía       93 %   crítico
- planta 4   ascensor     135 s   crítico
- planta 12  energía       78 %   atención
- planta 11  agua         138 kPa atención
- planta 5   energía       81 %   atención
- planta 2   ascensor      74 s   atención
sistemas:
- agua      avg   262.8 kPa ok 10 · atención 1 · crítico 1
- energía   avg    60.7 %   ok 9 · atención 2 · crítico 1
- ascensor  avg    46.4 s   ok 10 · atención 1 · crítico 1
```

## Ejemplo de entrada

Ver [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Formato: `{"building":"...","readings":[{"floor":1,"system":"water|power|elevator","value":280}]}`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1080","porta":10800}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/monitor` | analiza `{"building":"...","readings":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:10800`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un organizador local de las lecturas que aportas, con umbrales ilustrativos: no son sensores calibrados ni un sistema de gestión de edificios. **No** sustituye al administrador del edificio (síndico), la inspección de ingeniería ni el mantenimiento profesional, y no detecta fallas que no midas. Ante problemas reales de agua, electricidad o ascensor, llama a profesionales cualificados.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
