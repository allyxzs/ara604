package main

import (
	"fmt"
	"strings"
)

// GerarGraficoSVG desenha, de forma determinística, barras de
// roteados/filtrados/rejeitados por endpoint a partir da demo.
func GerarGraficoSVG() string {
	h, _ := RodarDemo()
	type cont struct{ roteados, filtrados, rejeitados int }
	ordem := []string{"pedidos", "pagamentos", "alertas", "desconhecido"}
	conts := map[string]*cont{}
	for _, id := range ordem {
		conts[id] = &cont{}
	}
	for _, d := range h.Historico {
		c, ok := conts[d.Endpoint]
		if !ok {
			c = &cont{}
			conts[d.Endpoint] = c
			ordem = append(ordem, d.Endpoint)
		}
		switch d.Status {
		case "roteado":
			c.roteados++
		case "filtrado":
			c.filtrados++
		case "rejeitado":
			c.rejeitados++
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#2b1d12"/>` + "\n")
	b.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#f3d9a4">ARA 604 Webhooks Hub — decisões por campainha</text>` + "\n")
	b.WriteString(`<text x="40" y="76" font-family="Georgia,serif" font-size="15" fill="#cbb28a">Demo offline: 8 eventos fictícios, entregas simuladas localmente</text>` + "\n")
	cores := []struct {
		nome string
		cor  string
		get  func(*cont) int
	}{
		{"roteados", "#d9a441", func(c *cont) int { return c.roteados }},
		{"filtrados", "#7a9e7e", func(c *cont) int { return c.filtrados }},
		{"rejeitados", "#b5563c", func(c *cont) int { return c.rejeitados }},
	}
	for i, c := range cores {
		x := 40 + i*170
		fmt.Fprintf(&b, `<rect x="%d" y="96" width="18" height="18" fill="%s"/><text x="%d" y="111" font-family="Georgia,serif" font-size="15" fill="#f3e5c8">%s</text>`+"\n", x, c.cor, x+26, c.nome)
	}
	const baseY, escala = 390, 70
	for i, id := range ordem {
		c := conts[id]
		grupoX := 70 + i*185
		for j, serie := range cores {
			v := serie.get(c)
			alt := v * escala
			x := grupoX + j*44
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="38" height="%d" fill="%s"/>`+"\n", x, baseY-alt, alt, serie.cor)
			fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#f3e5c8">%d</text>`+"\n", x+19, baseY-alt-8, v)
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#f3d9a4">%s</text>`+"\n", grupoX+62, baseY+28, id)
	}
	fmt.Fprintf(&b, `<line x1="40" y1="%d" x2="780" y2="%d" stroke="#8a6a3f" stroke-width="2"/>`+"\n", baseY, baseY)
	b.WriteString("</svg>\n")
	return b.String()
}
