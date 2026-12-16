package main

import (
	"strings"
	"testing"
)

func TestPaletaDeterministica(t *testing.T) {
	a, _ := GerarSistema(EventoDemo())
	b, _ := GerarSistema(EventoDemo())
	if len(a.Paleta) != 5 || a.Paleta[0].Hex != b.Paleta[0].Hex || a.Resumo != b.Resumo {
		t.Fatalf("paleta não determinística: %+v vs %+v", a.Paleta, b.Paleta)
	}
	for _, c := range a.Paleta {
		if len(c.Hex) != 7 || c.Hex[0] != '#' {
			t.Fatalf("hex inválido: %s", c.Hex)
		}
	}
}

func TestNomeMudaPaleta(t *testing.T) {
	e := EventoDemo()
	e.Nome = "Baile da Serra"
	a, _ := GerarSistema(EventoDemo())
	b, _ := GerarSistema(e)
	if a.Paleta[0].Hex == b.Paleta[0].Hex && a.Paleta[2].Hex == b.Paleta[2].Hex {
		t.Fatal("nomes diferentes deveriam gerar paletas diferentes")
	}
}

func TestContraste(t *testing.T) {
	if c := Contraste("#000000", "#FFFFFF"); c < 20.9 || c > 21.1 {
		t.Fatalf("preto/branco deveria ser ~21, veio %.2f", c)
	}
	if Contraste("#FFFFFF", "#FFFFFF") != 1 {
		t.Fatal("mesma cor deveria ter contraste 1")
	}
	s, _ := GerarSistema(EventoDemo())
	if s.Paleta[3].ContrastePapel < 7 {
		t.Fatalf("cor Noite sobre papel deveria passar de 7:1, veio %.2f", s.Paleta[3].ContrastePapel)
	}
}

func TestCronogramaOrdenadoEDatas(t *testing.T) {
	s, _ := GerarSistema(EventoDemo()) // 20/12/2026
	if s.Cronograma[0].Quando != "D-30" || s.Cronograma[0].Data != "20/11/2026" {
		t.Fatalf("primeira etapa inesperada: %+v", s.Cronograma[0])
	}
	ultima := s.Cronograma[len(s.Cronograma)-1]
	if ultima.Quando != "D+1" || ultima.Data != "21/12/2026" {
		t.Fatalf("última etapa inesperada: %+v", ultima)
	}
}

func TestQuantidades(t *testing.T) {
	s, _ := GerarSistema(EventoDemo())     // público 800
	if s.Aplicacoes[0].Quantidade != 900 { // 800 + 10% + 20
		t.Fatalf("credenciais: esperado 900, veio %d", s.Aplicacoes[0].Quantidade)
	}
	if s.Aplicacoes[5].Quantidade != 800 {
		t.Fatalf("pulseiras: esperado 800, veio %d", s.Aplicacoes[5].Quantidade)
	}
}

func TestSVGsEscapamNome(t *testing.T) {
	e := EventoDemo()
	e.Nome = "Rock & <Roll>"
	s, _ := GerarSistema(e)
	for nome, svg := range s.SVGs {
		if !strings.HasPrefix(svg, "<svg") || strings.Contains(svg, "<Roll>") {
			t.Fatalf("svg %s sem escape ou inválido", nome)
		}
		if !strings.Contains(svg, "Rock &amp;") {
			t.Fatalf("svg %s sem o nome escapado", nome)
		}
	}
}

func TestValidacao(t *testing.T) {
	casos := []Evento{
		{Nome: "", Tipo: "show", Publico: 10, Data: "2026-12-20"},
		{Nome: "X", Tipo: "feira", Publico: 10, Data: "2026-12-20"},
		{Nome: "X", Tipo: "show", Publico: 0, Data: "2026-12-20"},
		{Nome: "X", Tipo: "show", Publico: 10, Data: "20/12/2026"},
	}
	for i, e := range casos {
		if _, err := GerarSistema(e); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestTipografiaEscala(t *testing.T) {
	s, _ := GerarSistema(EventoDemo())
	if len(s.Tipografia.Escala) != 6 || s.Tipografia.Escala[0] != 12 {
		t.Fatalf("escala inesperada: %v", s.Tipografia.Escala)
	}
	for i := 1; i < len(s.Tipografia.Escala); i++ {
		if s.Tipografia.Escala[i] <= s.Tipografia.Escala[i-1] {
			t.Fatal("escala deve crescer")
		}
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if RelatorioDemo() != RelatorioDemo() || GraficoSVG() != GraficoSVG() {
		t.Fatal("demo/gráfico devem ser determinísticos")
	}
	if !strings.Contains(RelatorioDemo(), "Festival Aurora") || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("demo/gráfico sem conteúdo esperado")
	}
}
