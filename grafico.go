package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha a paleta e a linha do tempo das peças da demo.
// Determinístico byte a byte (make check faz diff).
func GraficoSVG() string {
	s, _ := GerarSistema(EventoDemo())
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 460" font-family="sans-serif">` + "\n")
	b.WriteString(`<rect width="920" height="460" fill="#FBF6EC"/>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="52" font-size="27" font-weight="700" fill="#2B2118">%s — paleta e cronograma</text>`+"\n", esc(s.Evento.Nome))
	for i, c := range s.Paleta {
		x := 36 + i*172
		fmt.Fprintf(&b, `<rect x="%d" y="76" width="152" height="104" rx="10" fill="%s"/><text x="%d" y="206" font-size="15" font-weight="700" fill="#2B2118">%s</text><text x="%d" y="228" font-size="14" fill="#6B5B49">%s</text>`+"\n",
			x, c.Hex, x, c.Nome, x, c.Hex)
	}
	b.WriteString(`<line x1="36" y1="330" x2="884" y2="330" stroke="#B09A7E" stroke-width="3"/>` + "\n")
	n := len(s.Cronograma)
	for i, e := range s.Cronograma {
		x := 56 + i*(808/max(1, n-1))
		cor := s.Paleta[i%3].Hex
		fmt.Fprintf(&b, `<circle cx="%d" cy="330" r="11" fill="%s"/><text x="%d" y="306" text-anchor="middle" font-size="14" font-weight="700" fill="#2B2118">%s</text><text x="%d" y="362" text-anchor="middle" font-size="12" fill="#6B5B49">%s</text>`+"\n",
			x, cor, x, e.Quando, x, e.Data[:5])
	}
	b.WriteString(`<text x="36" y="424" font-size="14" fill="#6B5B49">do post de anúncio (D-30) ao agradecimento (D+1) — gerado pelo próprio ara862</text></svg>` + "\n")
	return b.String()
}
