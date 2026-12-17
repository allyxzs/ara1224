# ARA 1224 · Simulador de Entregas

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo do ARA 1224](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1224 logo" width="96" align="left">

**Teste cenários e custos de entregas antes de as vans saírem.**

Simula cenários e custos de entregas a partir de entregas, veículos, distância, combustível, tempo de motorista e capacidade, com variantes de sensibilidade.

<br clear="left">

![Página do ARA 1224](assets/print.png)

## O que faz

- Simula cenários e custos de entregas a partir de entregas, veículos, distância, combustível, tempo de motorista e capacidade, com variantes de sensibilidade.
- Página trilíngue: interface completa em inglês (padrão), português e espanhol, seletor EN/PT/ES visível, preferência salva em `localStorage`, layout responsivo nos três idiomas.
- API JSON local e CLI com demo determinística offline (dados fictícios, data de referência fixa 2026-12-17) e gráfico gerado pelo próprio agente.

![Gráfico do ARA 1224 gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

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

## Como rodar

Requer apenas a biblioteca padrão / runtime de Go — zero dependências, sem conta, sem rede externa.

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

## Testes

Os testes cobrem o núcleo, a API HTTP e os três idiomas (chaves i18n equivalentes, seletor, preferência salva e os três READMEs linkados). `make check` também compara o gráfico gerado e roda a demo e o exemplo.

```console
make check
```

## Privacidade

Roda só em `127.0.0.1:12240`. Nada sai da sua máquina: sem telemetria, sem CDN, sem nuvem. A entrada fica no seu navegador/terminal, salvo se você mesmo compartilhar.

## Limites honestos

Simulação aritmética simples: exclui pedágios, impostos, manutenção, devoluções e trânsito real; não é aconselhamento financeiro nem cotação de transportadora.

## Licença

MIT © 2026 allyxzs. Part of the ARA family (12xx — Work, Business & Production).
