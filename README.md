# ARA 723 — Débito Técnico

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo: caderneta de fiado com saldo em minutos">

**O mapa do que pagar primeiro.** A caderneta de fiado do seu código,
em Go (só stdlib): cada dívida entra com **principal** (minutos
estimados para pagar), **juros** (o risco de deixar para depois, de 1 a
5) e **prioridade = principal × juros**. A lista sai ordenada — a conta
mais cara de adiar, no topo. Roda 100% na sua máquina, sem nuvem.

## O que faz

Varre um arquivo ou uma pasta inteira (recursivo, pulando pastas
ocultas, `node_modules` e `target`) e lança na caderneta:

- **marcadores** `HACK` (90 min, juros 5), `FIXME` (60, 4), `XXX`
  (45, 3) e `TODO` (30, 2), com arquivo e linha;
- **função longa** (>30 linhas) e **complexidade** alta (>12 decisões);
- **duplicação** de linhas, **arquivo longo** (>400 linhas);
- **sem testes**: pasta de código sem nenhum arquivo de teste entra
  como dívida de 120 min com juros 4.

O fechamento soma o principal por tipo e em horas — o tamanho real do
fiado. A interface web é a própria **caderneta de mercearia**: papel
pautado, margem vermelha, furos de espiral, carimbo FIADO e contas que
você **risca ao pagar**, vendo o saldo cair na hora.

## Demo (valores conferidos)

`./bin/ara723 demo` fecha a caderneta da mercearia de `exemplo/`:

```
10 dívidas em 2 arquivo(s) · principal 659 min (11.0 h)
  1. [sem-testes] nenhum arquivo de teste na pasta — 120 min × juros 4 = prioridade 480
  2. [complexidade] função ProcessarPedido com complexidade 15 — prioridade 480
  3. [hack] HACK: arredonda na mão até o caixa novo chegar — 90 min × juros 5 = 450
  4. [fixme] FIXME: desconto duplicado em pedido grande — 240
  5. [funcao-longa] função ProcessarPedido com 37 linhas — 222
  6. [xxx] XXX: prateleira 4 conta dobrado — 135
  7. [duplicacao] linha repetida 4×: registrar(total) — 120
  8–10. [todo] três TODOs de 30 min — prioridade 60 cada
por tipo (min): complexidade=120 duplicacao=60 fixme=60 funcao-longa=74
                hack=90 sem-testes=120 todo=90 xxx=45
```

![print da interface](assets/print.png)

![gráfico do principal por tipo](assets/grafico.svg)

## Como rodar

```sh
./bin/ara723 demo                 # demo determinística offline
./bin/ara723 analisar .           # caderneta da pasta atual
./bin/ara723 analisar exemplo     # os mesmos 10 itens da demo
./bin/ara723 grafico assets/grafico.svg
./bin/ara723 serve                # http://127.0.0.1:7230/
./bin/ara723 --version
```

## Interface web e API JSON

`serve` sobe só em `127.0.0.1:7230`:

- `GET /` — a caderneta (risque as contas pagas)
- `GET /api/health` — `{"ok":true,"agente":"ara723",...}`
- `GET /api/demo` — caderneta da demo em JSON
- `POST /api/analisar` — `{"nome": "x.txt", "texto": "..."}` → caderneta

## Testes

```sh
make test    # go vet + go test: núcleo, gráfico, servidor
make check   # testes + gráfico byte a byte + demo
```

## Privacidade

Local e privado por desenho: sem rede externa, sem CDN, sem telemetria.
Seu código e suas dívidas nunca saem da máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
