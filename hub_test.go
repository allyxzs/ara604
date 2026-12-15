package main

import (
	"strings"
	"testing"
)

func TestCasaEvento(t *testing.T) {
	casos := []struct {
		padrao, tipo string
		quer         bool
	}{
		{"order.created", "order.created", true},
		{"order.created", "order.cancelled", false},
		{"payment.*", "payment.approved", true},
		{"payment.*", "payments.approved", false},
		{"*", "qualquer.coisa", true},
		{"*", "", false},
	}
	for _, c := range casos {
		if got := CasaEvento(c.padrao, c.tipo); got != c.quer {
			t.Errorf("CasaEvento(%q,%q)=%v, quer %v", c.padrao, c.tipo, got, c.quer)
		}
	}
}

func TestRegras(t *testing.T) {
	p := map[string]any{"status": "pago", "total": 249.90, "obs": "entrega expressa"}
	if !AvaliaRegra(Regra{"status", "equals", "pago"}, p) {
		t.Error("equals deveria passar")
	}
	if AvaliaRegra(Regra{"status", "equals", "pendente"}, p) {
		t.Error("equals não deveria passar")
	}
	if !AvaliaRegra(Regra{"obs", "contains", "expressa"}, p) {
		t.Error("contains deveria passar")
	}
	if !AvaliaRegra(Regra{"total", "gte", "100"}, p) {
		t.Error("gte deveria passar")
	}
	if AvaliaRegra(Regra{"total", "gte", "300"}, p) {
		t.Error("gte não deveria passar")
	}
	if !AvaliaRegra(Regra{"status", "exists", ""}, p) || AvaliaRegra(Regra{"nada", "exists", ""}, p) {
		t.Error("exists incorreto")
	}
}

func TestDemoDeterministica(t *testing.T) {
	_, e := RodarDemo()
	if e.Recebidos != 8 || e.Roteados != 4 || e.Filtrados != 3 || e.Rejeitados != 1 || e.Entregas != 5 {
		t.Fatalf("estatísticas inesperadas: %+v", e)
	}
	if e.PorDestino["financeiro"] != 3 || e.PorDestino["estoque"] != 1 || e.PorDestino["suporte"] != 1 {
		t.Fatalf("destinos inesperados: %v", e.PorDestino)
	}
}

func TestMascaramento(t *testing.T) {
	p := map[string]any{"api_token": "tok_demo_9f27c1ab", "valor": 10.0,
		"aninhado": map[string]any{"senha": "segredo123"}}
	m := MascararPayload(p)
	if m["api_token"] != "••••c1ab" {
		t.Errorf("token mascarado = %v", m["api_token"])
	}
	if m["aninhado"].(map[string]any)["senha"] != "••••o123" {
		t.Errorf("senha aninhada = %v", m["aninhado"])
	}
	if p["api_token"] != "tok_demo_9f27c1ab" {
		t.Error("payload original foi alterado")
	}
	if Mascarar("abc") != "••••" {
		t.Error("segredo curto deveria virar só ••••")
	}
}

func TestAssinaturaHMAC(t *testing.T) {
	corpo := []byte(`{"tipo":"order.created"}`)
	assinatura := Assinar("segredo-de-teste", corpo)
	if !strings.HasPrefix(assinatura, "sha256=") || len(assinatura) != 7+64 {
		t.Fatalf("formato inesperado: %s", assinatura)
	}
	if !VerificarAssinatura("segredo-de-teste", corpo, assinatura) {
		t.Error("assinatura válida recusada")
	}
	if VerificarAssinatura("outro-segredo", corpo, assinatura) {
		t.Error("assinatura com segredo errado aceita")
	}
	if VerificarAssinatura("segredo-de-teste", []byte(`{"tipo":"x"}`), assinatura) {
		t.Error("corpo adulterado aceito")
	}
}

func TestEndpointDesativadoESemTipo(t *testing.T) {
	h := NovoHub([]Endpoint{{ID: "x", Evento: "*", Destinos: []string{"a"}, Ativo: false}})
	if d := h.Receber(Evento{ID: "1", Endpoint: "x", Tipo: "a.b"}); d.Status != "filtrado" {
		t.Errorf("desativado: %s", d.Status)
	}
	if d := h.Receber(Evento{ID: "2", Endpoint: "x"}); d.Status != "rejeitado" {
		t.Errorf("sem tipo: %s", d.Status)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GerarGraficoSVG(), GerarGraficoSVG()
	if a != b {
		t.Error("gráfico não é determinístico")
	}
	for _, trecho := range []string{"pedidos", "pagamentos", "alertas", "desconhecido", "<svg"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}
