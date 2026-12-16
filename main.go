package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 862 — Identidade de Eventos
A mesa de produção acende: sistema visual de festas, shows e
conferências 100% local (Go, só biblioteca padrão).

Uso:
  ara862 demo                          Festival Aurora (demo fixa)
  ara862 sistema exemplo/evento.json   sistema completo em JSON
  ara862 sistema exemplo/evento.json --svg pasta
                                       grava credencial/palco/post .svg
  ara862 grafico [arquivo]             paleta + cronograma em SVG
  ara862 serve [porta]                 mesa em http://127.0.0.1:8620
  ara862 --version                     mostra a versão

Nada é enviado para a rede: o servidor escuta só em 127.0.0.1.
`

func falhar(formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+formato+"\n", args...)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Print(ajuda)
	case "--version", "-v":
		fmt.Println("ARA 862 Identidade de Eventos " + versao)
	case "demo":
		fmt.Print(RelatorioDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			falhar("%v", err)
		}
		fmt.Println("gráfico gravado em " + destino)
	case "sistema":
		if len(args) < 2 {
			falhar("uso: ara862 sistema <evento.json> [--svg pasta]")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar("%v", err)
		}
		var e Evento
		if err := json.Unmarshal(dados, &e); err != nil {
			falhar("JSON inválido: %v", err)
		}
		s, err := GerarSistema(e)
		if err != nil {
			falhar("%v", err)
		}
		if len(args) > 3 && args[2] == "--svg" {
			if err := os.MkdirAll(args[3], 0o755); err != nil {
				falhar("%v", err)
			}
			for nome, svg := range s.SVGs {
				if err := os.WriteFile(filepath.Join(args[3], nome+".svg"), []byte(svg+"\n"), 0o644); err != nil {
					falhar("%v", err)
				}
			}
			fmt.Println(s.Resumo)
			fmt.Println("SVGs gravados em " + args[3] + "/ (credencial, palco, post)")
			return
		}
		saida, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		porta := PortaPadrao
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil {
				falhar("porta inválida: %s", args[1])
			}
			porta = p
		}
		if err := Servir(porta); err != nil {
			falhar("%v", err)
		}
	default:
		falhar("comando desconhecido %q (veja --help)", args[0])
	}
}
