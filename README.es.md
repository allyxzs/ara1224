# ARA 1224 · Simulador de Entregas

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demostración de ARA 1224](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1224 logo" width="96" align="left">

**Pruebe escenarios y costos de entregas antes de que salgan las furgonetas.**

Simula escenarios y costos de entregas a partir de entregas, vehículos, distancia, combustible, tiempo de conductor y capacidad, con variantes de sensibilidad.

<br clear="left">

![Página de ARA 1224](assets/print.png)

## Qué hace

- Simula escenarios y costos de entregas a partir de entregas, vehículos, distancia, combustible, tiempo de conductor y capacidad, con variantes de sensibilidad.
- Página trilingüe: interfaz completa en inglés (predeterminado), portugués y español, selector EN/PT/ES visible, preferencia guardada en `localStorage`, diseño adaptable en los tres idiomas.
- API JSON local y CLI con demostración determinista sin conexión (datos ficticios, fecha de referencia fija 2026-12-17) y gráfico generado por el propio agente.

![Gráfico de ARA 1224 generado por el agente](assets/grafico.svg)

## Ejemplo real (demostración determinista)

```console
$ ./bin/ara1224 demo
ARA 1224 Delivery Simulator — demo (fictional scenario) (2026-12-17)
Routes: 4 · Total km: 720.00 · Hours: 34.50 · Capacity use: 85.71%
Fuel: 464.00 · Labor: 966.00 · Fixed: 720.00 · Total: 2150.00 · Per delivery: 17.92
  base             total 2150.00 · per delivery 17.92 · routes 4 · hours 34.50
  plus_vehicle     total 2330.00 · per delivery 19.42 · routes 5 · hours 34.50
  minus_vehicle    total 1970.00 · per delivery 16.42 · routes 4 · hours 34.50
  larger_capacity  total 2150.00 · per delivery 17.92 · routes 4 · hours 34.50
  slower_traffic   total 2307.50 · per delivery 19.23 · routes 4 · hours 40.13
Recommendations: rec_vehicle, rec_traffic
```

## Cómo ejecutar

Solo requiere la biblioteca estándar / runtime de Go — cero dependencias, sin cuenta, sin red externa.

```console
./bin/ara1224 --version
./bin/ara1224 demo
./bin/ara1224 simulate exemplo/cenario.json
./bin/ara1224 grafico > assets/grafico.svg
./bin/ara1224 serve        # http://127.0.0.1:12240
make check
```

## API

| Method | Route | Description |
|---|---|---|
| GET | `/` | Trilingual page (EN default / PT / ES) |
| GET | `/api/health` | `{"ok":true,"agente":"ara1224","porta":12240}` |
| GET | `/api/demo` | Deterministic demo result as JSON |
| POST | `/api/simulate` | Main analysis; JSON body as in `exemplo/cenario.json` |

## Pruebas

Las pruebas cubren el núcleo, la API HTTP y los tres idiomas (claves i18n equivalentes, selector, preferencia guardada y los tres README enlazados). `make check` también compara el gráfico generado y ejecuta la demostración y el ejemplo.

```console
make check
```

## Privacidad

Se ejecuta solo en `127.0.0.1:12240`. Nada sale de su máquina: sin telemetría, sin CDN, sin nube. La entrada queda en su navegador/terminal, salvo que usted la comparta.

## Límites honestos

Simulación aritmética simple: excluye peajes, impuestos, mantenimiento, devoluciones y tráfico real; no es asesoramiento financiero ni cotización de transportista.

## Licencia

MIT © 2026 allyxzs. Part of the ARA family (12xx — Work, Business & Production).
