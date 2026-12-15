# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão: hub local de webhooks com endpoints (campainhas), filtros
  por padrão de evento e regras de payload, roteamento para destinos nomeados
  e histórico de decisões.
- Demo offline determinística com 8 eventos fictícios; entregas simuladas
  localmente e segredos sempre mascarados.
- Assinatura e verificação HMAC-SHA256 (`assinar`/`verificar`) com segredo
  vindo do ambiente; encaminhamento real só com `--encaminhar URL` indicada
  pelo usuário.
- Painel de campainhas de hotel em `127.0.0.1:6040`, gráfico SVG determinístico
  e testes do núcleo, da API e do mascaramento.
