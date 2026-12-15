# ARA 604 — Webhooks Hub

![Demonstração do painel de campainhas](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 604: campainha de recepção de hotel">

**Toque a campainha certa: cada webhook é recebido, filtrado e roteado — com histórico, sem sair da sua máquina.**

O Webhooks Hub é um painel de campainhas de hotel para os seus webhooks: cada
endpoint é uma sineta com padrão de evento (`order.created`, `payment.*`),
regras de filtro sobre o payload (`status equals pago`) e destinos nomeados
(estoque, financeiro, suporte). Tudo roda localmente, só com a biblioteca
padrão do Go — sem nuvem, sem conta, sem dependências.

## O que ele faz

- **Recebe e decide**: cada evento vira uma decisão registrada no histórico —
  `roteado`, `filtrado` (com o motivo) ou `rejeitado`.
- **Filtra de verdade**: padrão de evento exato, com curinga (`payment.*`) ou
  `*`, mais regras `equals`, `contains`, `exists` e `gte` sobre campos do JSON.
- **Roteia para destinos nomeados** e conta as entregas por destino.
- **Mascara segredos**: qualquer chave com `token`, `secret`, `senha`,
  `password`, `authorization`, `api_key` etc. aparece como `••••c1ab` na
  saída, na UI e no histórico — inclusive aninhada.
- **Assina e verifica** webhooks com HMAC-SHA256 no formato `sha256=<hex>`,
  com o segredo vindo da variável de ambiente `ARA604_SEGREDO` (nunca impresso).
- **Integração real só quando você manda**: sem `--encaminhar`, a entrega é
  simulada localmente e rotulada como tal. Com `--encaminhar URL`, faz POST
  apenas para a URL que você indicar explicitamente.

## Demonstração (offline e determinística)

```console
$ ./bin/ara604 demo
ARA 604 Webhooks Hub — demonstração offline (entregas simuladas localmente)
Painel de campainhas: pedidos, pagamentos, alertas
evt-001  pedidos      order.created      roteado    destinos=[estoque financeiro]  (padrão e regras atendidos)
evt-002  pedidos      order.created      filtrado   destinos=-  (regra não atendida: status equals pago)
evt-003  pedidos      order.cancelled    filtrado   destinos=-  (tipo order.cancelled não casa com o padrão order.created)
evt-004  pagamentos   payment.approved   roteado    destinos=[financeiro]  (padrão e regras atendidos)
evt-005  pagamentos   payment.refunded   roteado    destinos=[financeiro]  (padrão e regras atendidos)
evt-006  alertas      alert.critical     roteado    destinos=[suporte]  (padrão e regras atendidos)
evt-007  alertas      alert.info         filtrado   destinos=-  (regra não atendida: nivel equals critico)
evt-008  desconhecido misc.ping          rejeitado  destinos=-  (endpoint inexistente: desconhecido)
Resumo: 8 recebidos, 4 roteados, 3 filtrados, 1 rejeitados, 5 entregas simuladas
Destino estoque: 1 entrega(s)
Destino financeiro: 3 entrega(s)
Destino suporte: 1 entrega(s)
```

São 8 eventos fictícios fixos: 4 roteados, 3 filtrados, 1 rejeitado e 5
entregas simuladas (financeiro recebe 3; estoque e suporte, 1 cada). O
`api_token` do evento de pagamento aparece mascarado como `••••c1ab`.

![Painel de campainhas com os dados da demo](assets/print.png)

![Gráfico de decisões por campainha](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara604 demo                       # demonstração offline
./bin/ara604 serve                      # painel em http://127.0.0.1:6040
./bin/ara604 grafico assets/grafico.svg # regenera o gráfico (determinístico)
./bin/ara604 receber --endpoint pedidos < exemplo/pedido-pago.json
```

O comando `receber` lê um JSON do stdin — um payload puro com `--tipo`, ou o
formato `{"tipo": "...", "payload": {...}}` — e imprime a decisão em JSON,
com o payload mascarado. Para encaminhar de verdade para um serviço seu:

```bash
./bin/ara604 receber --endpoint pedidos --encaminhar https://seu-servico.exemplo/hook < exemplo/pedido-pago.json
```

Assinatura HMAC (o segredo fica no ambiente, nunca é impresso):

```bash
export ARA604_SEGREDO='seu-segredo'
./bin/ara604 assinar < exemplo/pedido-pago.json
./bin/ara604 verificar --assinatura sha256=<hex> < exemplo/pedido-pago.json
```

Os endpoints de exemplo estão em [`exemplo/endpoints.json`](exemplo/endpoints.json).

## Interface web

`./bin/ara604 serve` sobe o painel de campainhas em `127.0.0.1:6040` (só
localhost). Toque numa sineta para simular a chegada de um evento daquele
endpoint: a luz acende, a campainha balança e a decisão entra no livro de
registro da recepção, com os contadores atualizados.

## API JSON

| Rota | Descrição |
|---|---|
| `GET /` | painel de campainhas (HTML inline, sem CDN) |
| `GET /api/health` | `{"status":"ok","agente":"ara604","nome":"Webhooks Hub","porta":6040}` |
| `GET /api/demo` | endpoints, histórico e estatísticas da demo |
| `POST /api/receber` | recebe `{"id","endpoint","tipo","payload"}` e devolve a decisão (entrega simulada, payload mascarado) |

## Testes

```bash
make test    # go vet + go test ./...
make check   # testes + gráfico byte a byte + demo
```

Os testes cobrem o casamento de padrões, as regras de filtro, o mascaramento
recursivo, a assinatura HMAC (válida, segredo errado e corpo adulterado), os
totais determinísticos da demo e o servidor (`/api/health`, UI e
`POST /api/receber`).

## Privacidade

Local e privado por construção: o servidor escuta só em `127.0.0.1`, a demo e
os testes são 100% offline com dados fictícios, segredos nunca são gravados
nem exibidos por inteiro, e nenhuma conexão externa acontece sem uma URL
indicada explicitamente por você em `--encaminhar`.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
