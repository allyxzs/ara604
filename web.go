package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

type servidor struct {
	mu  sync.Mutex
	hub *Hub
}

func novoServidor() *servidor {
	h, _ := RodarDemo()
	return &servidor{hub: h}
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Rotas monta o mux local: UI, health, demo e recebimento simulado.
func (s *servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(PaginaHTML))
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "agente": "ara604", "nome": "Webhooks Hub", "porta": 6040,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		escreverJSON(w, http.StatusOK, map[string]any{
			"endpoints": s.hub.Endpoints, "historico": s.hub.Historico,
			"estatisticas": s.hub.Estatisticas(), "entrega": "simulada-local",
		})
	})
	mux.HandleFunc("POST /api/receber", func(w http.ResponseWriter, r *http.Request) {
		var ev Evento
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&ev); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		d := s.hub.Receber(ev)
		escreverJSON(w, http.StatusOK, map[string]any{
			"decisao": d, "historico": s.hub.Historico, "estatisticas": s.hub.Estatisticas(),
		})
	})
	return mux
}
