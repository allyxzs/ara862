package main

import (
	"fmt"
	"strings"
)

// EventoDemo é fictício e fixo: a demo é determinística e offline.
func EventoDemo() Evento {
	return Evento{Nome: "Festival Aurora", Tipo: "show", Publico: 800,
		Data: "2026-12-20", Cidade: "Curitiba", Clima: "noturno"}
}

func RelatorioDemo() string {
	s, _ := GerarSistema(EventoDemo())
	var b strings.Builder
	b.WriteString("ARA 862 · Identidade de Eventos — mesa de produção (demo fixa, offline)\n")
	b.WriteString(s.Resumo + "\n\nPaleta:\n")
	for _, c := range s.Paleta {
		fmt.Fprintf(&b, "  %-11s %s  contraste sobre papel %.2f:1  — %s\n", c.Nome, c.Hex, c.ContrastePapel, c.Papel)
	}
	fmt.Fprintf(&b, "\nTipografia: %s + %s (escala %.0f→%.0f pt)\n\nAplicações:\n",
		s.Tipografia.Display, s.Tipografia.Texto, s.Tipografia.Escala[0], s.Tipografia.Escala[len(s.Tipografia.Escala)-1])
	for _, a := range s.Aplicacoes {
		fmt.Fprintf(&b, "  %-26s %-28s x%-5d fechar D-%d\n", a.Peca, a.Medida, a.Quantidade, a.PrazoDias)
	}
	b.WriteString("\nCronograma de peças:\n")
	for _, e := range s.Cronograma {
		fmt.Fprintf(&b, "  %-4s %s  %s\n", e.Quando, e.Data, e.Tarefa)
	}
	b.WriteString("\nSVGs gerados: credencial.svg, palco.svg, post.svg (comando: sistema exemplo/evento.json --svg pasta)\n")
	return b.String()
}
