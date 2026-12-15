package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const versao = "1.0.0"

const ajuda = `ARA 604 Webhooks Hub — receba, filtre e roteie webhooks com histórico (local e privado).

Uso:
  ara604 demo                          demonstração offline determinística
  ara604 grafico [arquivo.svg]         gera o gráfico SVG da demo
  ara604 serve [--porta 6040]          painel de campainhas em 127.0.0.1
  ara604 receber --endpoint pedidos [--tipo order.created] [--encaminhar URL] < evento.json
                                       avalia um webhook JSON do stdin (payload ou {tipo,payload});
                                       sem --encaminhar, a entrega é só simulada localmente.
                                       --encaminhar faz POST real apenas para a URL que VOCÊ indicar.
  ara604 assinar < corpo.json          assina (HMAC-SHA256) com o segredo de ARA604_SEGREDO
  ara604 verificar --assinatura sha256=... < corpo.json
                                       confere a assinatura com ARA604_SEGREDO
  ara604 --version | --help

Segredos nunca são impressos: aparecem mascarados (••••1234).
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(ajuda)
		return
	}
	switch os.Args[1] {
	case "--version", "version":
		fmt.Println("ara604", versao)
	case "--help", "-h", "help":
		fmt.Print(ajuda)
	case "demo":
		imprimirDemo()
	case "grafico":
		svg := GerarGraficoSVG()
		if len(os.Args) > 2 {
			if err := os.WriteFile(os.Args[2], []byte(svg), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico gravado em", os.Args[2])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		porta := fs.Int("porta", 6040, "porta local")
		_ = fs.Parse(os.Args[2:])
		endereco := fmt.Sprintf("127.0.0.1:%d", *porta)
		fmt.Printf("ARA 604 Webhooks Hub em http://%s (só localhost)\n", endereco)
		srv := &http.Server{Addr: endereco, Handler: novoServidor().Rotas(),
			ReadHeaderTimeout: 5 * time.Second}
		falhar(srv.ListenAndServe())
	case "receber":
		if err := cmdReceber(os.Args[2:]); err != nil {
			falhar(err)
		}
	case "assinar", "verificar":
		if err := cmdAssinatura(os.Args[1], os.Args[2:]); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", os.Args[1], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func cmdReceber(args []string) error {
	fs := flag.NewFlagSet("receber", flag.ExitOnError)
	endpoint := fs.String("endpoint", "", "id do endpoint (pedidos|pagamentos|alertas)")
	tipo := fs.String("tipo", "", "tipo do evento (se não vier no JSON)")
	encaminhar := fs.String("encaminhar", "", "URL indicada por você para POST real do payload roteado")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *endpoint == "" {
		return fmt.Errorf("informe --endpoint")
	}
	corpo, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err != nil {
		return err
	}
	var bruto map[string]any
	if err := json.Unmarshal(corpo, &bruto); err != nil {
		return fmt.Errorf("JSON inválido: %w", err)
	}
	ev := Evento{ID: "evt-cli", Endpoint: *endpoint, Tipo: *tipo, Payload: bruto}
	if t, ok := bruto["tipo"].(string); ok && ev.Tipo == "" {
		ev.Tipo = t
	}
	if p, ok := bruto["payload"].(map[string]any); ok {
		ev.Payload = p
	}
	hub := NovoHub(EndpointsDemo())
	d := hub.Receber(ev)
	if *encaminhar != "" && d.Status == "roteado" {
		// Integração real: somente para a URL explicitamente indicada.
		req, err := http.NewRequest(http.MethodPost, *encaminhar, bytes.NewReader(corpo))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		cliente := &http.Client{Timeout: 10 * time.Second}
		resp, err := cliente.Do(req)
		if err != nil {
			return fmt.Errorf("encaminhamento falhou: %w", err)
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		d.Entrega = "encaminhada-usuario"
		d.Motivo += fmt.Sprintf("; POST para a URL indicada respondeu %d", resp.StatusCode)
	}
	saida, _ := json.MarshalIndent(d, "", "  ")
	fmt.Println(string(saida))
	return nil
}

func cmdAssinatura(comando string, args []string) error {
	segredo := os.Getenv("ARA604_SEGREDO")
	if segredo == "" {
		return fmt.Errorf("defina ARA604_SEGREDO no ambiente (o valor nunca é impresso)")
	}
	corpo, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err != nil {
		return err
	}
	if comando == "assinar" {
		fmt.Printf("segredo: %s\nassinatura: %s\n", Mascarar(segredo), Assinar(segredo, corpo))
		return nil
	}
	fs := flag.NewFlagSet("verificar", flag.ExitOnError)
	assinatura := fs.String("assinatura", "", "assinatura sha256=<hex> a conferir")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if VerificarAssinatura(segredo, corpo, *assinatura) {
		fmt.Println("assinatura válida")
		return nil
	}
	fmt.Println("assinatura INVÁLIDA")
	os.Exit(1)
	return nil
}
