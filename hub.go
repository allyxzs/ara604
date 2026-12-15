package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Regra é um filtro sobre um campo do payload (ex.: status equals pago).
type Regra struct {
	Campo    string `json:"campo"`
	Operador string `json:"operador"` // equals | contains | exists | gte
	Valor    string `json:"valor,omitempty"`
}

// Endpoint é uma "campainha" do painel: recebe um padrão de evento,
// filtra pelas regras e roteia para destinos nomeados.
type Endpoint struct {
	ID       string   `json:"id"`
	Nome     string   `json:"nome"`
	Evento   string   `json:"evento"` // exato, "payment.*" ou "*"
	Destinos []string `json:"destinos"`
	Regras   []Regra  `json:"regras,omitempty"`
	Ativo    bool     `json:"ativo"`
}

// Evento é um webhook recebido (payload já decodificado de JSON).
type Evento struct {
	ID         string            `json:"id"`
	Endpoint   string            `json:"endpoint"`
	Tipo       string            `json:"tipo"`
	RecebidoEm string            `json:"recebido_em"`
	Payload    map[string]any    `json:"payload"`
	Headers    map[string]string `json:"headers,omitempty"`
}

// Decisao é o resultado do roteamento de um evento.
type Decisao struct {
	EventoID          string         `json:"evento_id"`
	Endpoint          string         `json:"endpoint"`
	Tipo              string         `json:"tipo"`
	Status            string         `json:"status"` // roteado | filtrado | rejeitado
	Destinos          []string       `json:"destinos,omitempty"`
	Motivo            string         `json:"motivo"`
	PayloadMascarado  map[string]any `json:"payload_mascarado,omitempty"`
	Entrega           string         `json:"entrega"` // simulada-local | encaminhada-usuario | nenhuma
}

// Hub guarda endpoints e o histórico de decisões.
type Hub struct {
	Endpoints []Endpoint `json:"endpoints"`
	Historico []Decisao  `json:"historico"`
}

func NovoHub(eps []Endpoint) *Hub {
	cp := make([]Endpoint, len(eps))
	copy(cp, eps)
	return &Hub{Endpoints: cp}
}

func (h *Hub) buscar(id string) *Endpoint {
	for i := range h.Endpoints {
		if h.Endpoints[i].ID == id {
			return &h.Endpoints[i]
		}
	}
	return nil
}

// CasaEvento confere o padrão: "*", "prefixo.*" ou igualdade exata.
func CasaEvento(padrao, tipo string) bool {
	if padrao == "*" {
		return tipo != ""
	}
	if strings.HasSuffix(padrao, ".*") {
		return strings.HasPrefix(tipo, strings.TrimSuffix(padrao, "*"))
	}
	return padrao == tipo
}

func valorTexto(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%g", t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", t)
	}
}

// AvaliaRegra testa uma regra contra o payload.
func AvaliaRegra(r Regra, payload map[string]any) bool {
	v, ok := payload[r.Campo]
	switch r.Operador {
	case "exists":
		return ok
	case "equals":
		return ok && valorTexto(v) == r.Valor
	case "contains":
		return ok && strings.Contains(valorTexto(v), r.Valor)
	case "gte":
		if !ok {
			return false
		}
		var alvo float64
		if _, err := fmt.Sscanf(r.Valor, "%g", &alvo); err != nil {
			return false
		}
		n, isNum := v.(float64)
		return isNum && n >= alvo
	default:
		return false
	}
}

var chavesSecretas = []string{"token", "secret", "segredo", "senha", "password", "authorization", "api_key", "apikey", "assinatura"}

// Mascarar devolve •••• + últimos 4 caracteres (ou •••• se curto).
func Mascarar(s string) string {
	r := []rune(s)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••" + string(r[len(r)-4:])
}

func ehSecreta(chave string) bool {
	k := strings.ToLower(chave)
	for _, s := range chavesSecretas {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// MascararPayload copia o payload mascarando valores de chaves secretas,
// recursivamente. O original não é alterado.
func MascararPayload(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		if ehSecreta(k) {
			out[k] = Mascarar(valorTexto(v))
			continue
		}
		switch t := v.(type) {
		case map[string]any:
			out[k] = MascararPayload(t)
		case []any:
			cp := make([]any, len(t))
			for i, item := range t {
				if m, ok := item.(map[string]any); ok {
					cp[i] = MascararPayload(m)
				} else {
					cp[i] = item
				}
			}
			out[k] = cp
		default:
			out[k] = v
		}
	}
	return out
}

// Receber valida, filtra e roteia um evento, registrando no histórico.
// A entrega padrão é simulada localmente; encaminhamento real só acontece
// fora daqui, com URL indicada explicitamente pelo usuário.
func (h *Hub) Receber(ev Evento) Decisao {
	d := Decisao{
		EventoID: ev.ID, Endpoint: ev.Endpoint, Tipo: ev.Tipo,
		PayloadMascarado: MascararPayload(ev.Payload), Entrega: "nenhuma",
	}
	ep := h.buscar(ev.Endpoint)
	switch {
	case ev.Tipo == "":
		d.Status, d.Motivo = "rejeitado", "evento sem tipo"
	case ep == nil:
		d.Status, d.Motivo = "rejeitado", "endpoint inexistente: "+ev.Endpoint
	case !ep.Ativo:
		d.Status, d.Motivo = "filtrado", "endpoint desativado"
	case !CasaEvento(ep.Evento, ev.Tipo):
		d.Status, d.Motivo = "filtrado", fmt.Sprintf("tipo %s não casa com o padrão %s", ev.Tipo, ep.Evento)
	default:
		falhou := ""
		for _, r := range ep.Regras {
			if !AvaliaRegra(r, ev.Payload) {
				falhou = fmt.Sprintf("regra não atendida: %s %s %s", r.Campo, r.Operador, r.Valor)
				break
			}
		}
		if falhou != "" {
			d.Status, d.Motivo = "filtrado", falhou
		} else {
			d.Status = "roteado"
			d.Destinos = append([]string(nil), ep.Destinos...)
			d.Motivo = "padrão e regras atendidos"
			d.Entrega = "simulada-local"
		}
	}
	h.Historico = append(h.Historico, d)
	return d
}

// Estatisticas resume o histórico.
type Estatisticas struct {
	Recebidos  int            `json:"recebidos"`
	Roteados   int            `json:"roteados"`
	Filtrados  int            `json:"filtrados"`
	Rejeitados int            `json:"rejeitados"`
	Entregas   int            `json:"entregas_simuladas"`
	PorDestino map[string]int `json:"por_destino"`
}

func (h *Hub) Estatisticas() Estatisticas {
	e := Estatisticas{PorDestino: map[string]int{}}
	for _, d := range h.Historico {
		e.Recebidos++
		switch d.Status {
		case "roteado":
			e.Roteados++
			e.Entregas += len(d.Destinos)
			for _, dest := range d.Destinos {
				e.PorDestino[dest]++
			}
		case "filtrado":
			e.Filtrados++
		case "rejeitado":
			e.Rejeitados++
		}
	}
	return e
}

// DestinosOrdenados devolve os nomes de destino em ordem alfabética.
func (e Estatisticas) DestinosOrdenados() []string {
	nomes := make([]string, 0, len(e.PorDestino))
	for n := range e.PorDestino {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	return nomes
}

// Assinar calcula a assinatura HMAC-SHA256 no formato "sha256=<hex>",
// o mesmo usado por provedores comuns de webhook.
func Assinar(segredo string, corpo []byte) string {
	mac := hmac.New(sha256.New, []byte(segredo))
	mac.Write(corpo)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerificarAssinatura confere a assinatura em tempo constante.
func VerificarAssinatura(segredo string, corpo []byte, assinatura string) bool {
	esperada := Assinar(segredo, corpo)
	return hmac.Equal([]byte(esperada), []byte(strings.TrimSpace(assinatura)))
}
