package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoServidor().Rotas())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara604" || health["porta"] != float64(6040) {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("UI: %v %v", resp, err)
	}
	buf := make([]byte, 8192)
	n, _ := resp.Body.Read(buf)
	resp.Body.Close()
	if !strings.Contains(string(buf[:n]), "Recepção de Webhooks") {
		t.Error("UI sem o painel de campainhas")
	}
}

func TestReceberViaAPI(t *testing.T) {
	srv := httptest.NewServer(novoServidor().Rotas())
	defer srv.Close()
	corpo := `{"id":"evt-t1","endpoint":"pagamentos","tipo":"payment.approved","payload":{"valor":10,"api_token":"tok_abcdef1234"}}`
	resp, err := http.Post(srv.URL+"/api/receber", "application/json", strings.NewReader(corpo))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("receber: %v %v", resp, err)
	}
	defer resp.Body.Close()
	var saida struct {
		Decisao Decisao `json:"decisao"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&saida); err != nil {
		t.Fatal(err)
	}
	if saida.Decisao.Status != "roteado" || saida.Decisao.Entrega != "simulada-local" {
		t.Fatalf("decisão inesperada: %+v", saida.Decisao)
	}
	if saida.Decisao.PayloadMascarado["api_token"] != "••••1234" {
		t.Fatalf("token não mascarado: %v", saida.Decisao.PayloadMascarado)
	}
}

func TestReceberJSONInvalido(t *testing.T) {
	srv := httptest.NewServer(novoServidor().Rotas())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/receber", "application/json", strings.NewReader("{quebrado"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", resp.StatusCode)
	}
}
