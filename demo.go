package main

import "fmt"

// EndpointsDemo são as campainhas fixas da demonstração offline.
func EndpointsDemo() []Endpoint {
	return []Endpoint{
		{ID: "pedidos", Nome: "Pedidos da loja", Evento: "order.created",
			Destinos: []string{"estoque", "financeiro"}, Ativo: true,
			Regras: []Regra{{Campo: "status", Operador: "equals", Valor: "pago"}}},
		{ID: "pagamentos", Nome: "Pagamentos", Evento: "payment.*",
			Destinos: []string{"financeiro"}, Ativo: true},
		{ID: "alertas", Nome: "Alertas do servidor", Evento: "alert.*",
			Destinos: []string{"suporte"}, Ativo: true,
			Regras: []Regra{{Campo: "nivel", Operador: "equals", Valor: "critico"}}},
	}
}

// EventosDemo são 8 webhooks fictícios e determinísticos (sem rede).
func EventosDemo() []Evento {
	return []Evento{
		{ID: "evt-001", Endpoint: "pedidos", Tipo: "order.created", RecebidoEm: "2026-12-15T09:00:00-03:00",
			Payload: map[string]any{"pedido": "A-1042", "total": 249.90, "status": "pago"}},
		{ID: "evt-002", Endpoint: "pedidos", Tipo: "order.created", RecebidoEm: "2026-12-15T09:04:00-03:00",
			Payload: map[string]any{"pedido": "A-1043", "total": 59.90, "status": "pendente"}},
		{ID: "evt-003", Endpoint: "pedidos", Tipo: "order.cancelled", RecebidoEm: "2026-12-15T09:07:00-03:00",
			Payload: map[string]any{"pedido": "A-1039", "status": "cancelado"}},
		{ID: "evt-004", Endpoint: "pagamentos", Tipo: "payment.approved", RecebidoEm: "2026-12-15T09:10:00-03:00",
			Payload: map[string]any{"valor": 249.90, "metodo": "pix", "api_token": "tok_demo_9f27c1ab"}},
		{ID: "evt-005", Endpoint: "pagamentos", Tipo: "payment.refunded", RecebidoEm: "2026-12-15T09:22:00-03:00",
			Payload: map[string]any{"valor": 39.90, "metodo": "cartao"}},
		{ID: "evt-006", Endpoint: "alertas", Tipo: "alert.critical", RecebidoEm: "2026-12-15T09:31:00-03:00",
			Payload: map[string]any{"nivel": "critico", "mensagem": "disco acima de 90%"}},
		{ID: "evt-007", Endpoint: "alertas", Tipo: "alert.info", RecebidoEm: "2026-12-15T09:40:00-03:00",
			Payload: map[string]any{"nivel": "info", "mensagem": "backup concluido"}},
		{ID: "evt-008", Endpoint: "desconhecido", Tipo: "misc.ping", RecebidoEm: "2026-12-15T09:45:00-03:00",
			Payload: map[string]any{"origem": "teste"}},
	}
}

// RodarDemo processa os eventos fixos num hub novo.
func RodarDemo() (*Hub, Estatisticas) {
	h := NovoHub(EndpointsDemo())
	for _, ev := range EventosDemo() {
		h.Receber(ev)
	}
	return h, h.Estatisticas()
}

func imprimirDemo() {
	h, e := RodarDemo()
	fmt.Println("ARA 604 Webhooks Hub — demonstração offline (entregas simuladas localmente)")
	fmt.Println("Painel de campainhas: pedidos, pagamentos, alertas")
	for _, d := range h.Historico {
		dest := "-"
		if len(d.Destinos) > 0 {
			dest = fmt.Sprintf("%v", d.Destinos)
		}
		fmt.Printf("%s  %-12s %-18s %-10s destinos=%s  (%s)\n",
			d.EventoID, d.Endpoint, d.Tipo, d.Status, dest, d.Motivo)
	}
	fmt.Printf("Resumo: %d recebidos, %d roteados, %d filtrados, %d rejeitados, %d entregas simuladas\n",
		e.Recebidos, e.Roteados, e.Filtrados, e.Rejeitados, e.Entregas)
	for _, nome := range e.DestinosOrdenados() {
		fmt.Printf("Destino %s: %d entrega(s)\n", nome, e.PorDestino[nome])
	}
	fmt.Println("Segredos do payload aparecem mascarados (ex.: api_token ••••c1ab).")
	fmt.Println("Nenhuma conexão externa foi feita: integração real só com --encaminhar URL indicada por você.")
}
