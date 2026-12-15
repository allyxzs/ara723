package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha o principal (minutos) por tipo de dívida,
// determinístico byte a byte, no papel pautado da caderneta.
func GraficoSVG(c Caderneta) string {
	type par struct {
		tipo string
		min  int
	}
	var itens []par
	maximo := 1
	for tipo, min := range c.PorTipo {
		itens = append(itens, par{tipo, min})
		if min > maximo {
			maximo = min
		}
	}
	sort.Slice(itens, func(i, j int) bool {
		if itens[i].min != itens[j].min {
			return itens[i].min > itens[j].min
		}
		return itens[i].tipo < itens[j].tipo
	})
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#fdf6dd"/>` + "\n")
	for y := 40; y < 460; y += 32 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="820" y2="%d" stroke="#b9cfe8" stroke-width="1"/>`+"\n", y, y)
	}
	b.WriteString(`<line x1="72" y1="0" x2="72" y2="460" stroke="#e08a8a" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="96" y="58" font-family="cursive" font-size="30" fill="#31456e">Caderneta de fiado — principal por tipo</text>` + "\n")
	fmt.Fprintf(&b, `<text x="96" y="88" font-family="monospace" font-size="16" fill="#5a6a8a">%d dívidas · principal %d min (%.1f h) · pagar primeiro no topo da lista</text>`+"\n",
		c.TotalItens, c.PrincipalMin, c.PrincipalHoras)
	y := 122
	for _, item := range itens {
		w := 380 * item.min / maximo
		fmt.Fprintf(&b, `<text x="96" y="%d" font-family="monospace" font-size="15" fill="#31456e">%s</text>`+"\n", y+18, item.tipo)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%d" height="24" fill="#31456e"/>`+"\n", y, w)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="15" fill="#31456e">%d min</text>`+"\n", 308+w, y+18, item.min)
		y += 42
	}
	b.WriteString("</svg>\n")
	return b.String()
}
