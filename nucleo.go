package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
	"time"
)

// Evento é o pedido de identidade visual (festa, show ou conferência).
type Evento struct {
	Nome    string `json:"nome"`
	Tipo    string `json:"tipo"` // festa | show | conferencia
	Publico int    `json:"publico"`
	Data    string `json:"data"` // AAAA-MM-DD
	Cidade  string `json:"cidade"`
	Clima   string `json:"clima"` // ex.: noturno, diurno, tropical, minimalista
}

type Cor struct {
	Nome           string  `json:"nome"`
	Hex            string  `json:"hex"`
	Papel          string  `json:"papel"`
	ContrastePapel float64 `json:"contraste_sobre_papel"`
}

type Tipografia struct {
	Display string    `json:"display"`
	Texto   string    `json:"texto"`
	Escala  []float64 `json:"escala_pt"`
	Regra   string    `json:"regra"`
}

type Aplicacao struct {
	Peca       string `json:"peca"`
	Medida     string `json:"medida"`
	Quantidade int    `json:"quantidade"`
	PrazoDias  int    `json:"prazo_dias_antes"`
	Arquivo    string `json:"arquivo"`
}

type Etapa struct {
	Quando string `json:"quando"` // D-30, D-7, D+1...
	Data   string `json:"data"`
	Tarefa string `json:"tarefa"`
}

type Sistema struct {
	Evento     Evento            `json:"evento"`
	Paleta     []Cor             `json:"paleta"`
	Tipografia Tipografia        `json:"tipografia"`
	Aplicacoes []Aplicacao       `json:"aplicacoes"`
	Cronograma []Etapa           `json:"cronograma"`
	SVGs       map[string]string `json:"svgs"`
	Resumo     string            `json:"resumo"`
}

func Validar(e Evento) error {
	if strings.TrimSpace(e.Nome) == "" {
		return fmt.Errorf("nome do evento é obrigatório")
	}
	switch e.Tipo {
	case "festa", "show", "conferencia":
	default:
		return fmt.Errorf("tipo %q inválido (use festa, show ou conferencia)", e.Tipo)
	}
	if e.Publico <= 0 {
		return fmt.Errorf("publico deve ser positivo")
	}
	if _, err := time.Parse("2006-01-02", e.Data); err != nil {
		return fmt.Errorf("data %q inválida (use AAAA-MM-DD)", e.Data)
	}
	return nil
}

func hashTexto(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(s))))
	return h.Sum32()
}

// hslParaHex converte HSL (h em graus, s/l em 0..1) para #RRGGBB.
func hslParaHex(h, s, l float64) string {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return fmt.Sprintf("#%02X%02X%02X", int(math.Round((r+m)*255)), int(math.Round((g+m)*255)), int(math.Round((b+m)*255)))
}

func luminancia(hex string) float64 {
	var r, g, b int
	_, _ = fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	conv := func(v int) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*conv(r) + 0.7152*conv(g) + 0.0722*conv(b)
}

// Contraste WCAG entre duas cores hex.
func Contraste(a, b string) float64 {
	la, lb := luminancia(a), luminancia(b)
	if la < lb {
		la, lb = lb, la
	}
	return math.Round(((la+0.05)/(lb+0.05))*100) / 100
}

func paleta(e Evento) []Cor {
	base := map[string]float64{"festa": 320, "show": 265, "conferencia": 205}[e.Tipo]
	hue := base + float64(hashTexto(e.Nome+e.Clima)%50) - 25
	papel := hslParaHex(hue, 0.35, 0.96)
	defs := []struct {
		nome, papelUso string
		h, s, l        float64
	}{
		{"Primária", "fundo do palco e capa do post", hue, 0.72, 0.42},
		{"Secundária", "cordão da credencial e faixas", hue + 42, 0.68, 0.50},
		{"Acento", "chamadas, selos e horário", hue + 180, 0.85, 0.55},
		{"Noite", "texto sobre papel e rodapés", hue, 0.45, 0.14},
		{"Papel", "fundo de credencial e programa", hue, 0.35, 0.96},
	}
	cores := make([]Cor, 0, len(defs))
	for _, d := range defs {
		hex := hslParaHex(d.h, d.s, d.l)
		cores = append(cores, Cor{Nome: d.nome, Hex: hex, Papel: d.papelUso, ContrastePapel: Contraste(hex, papel)})
	}
	return cores
}

func tipografia(e Evento) Tipografia {
	pares := map[string][2]string{
		"festa":       {"Archivo Black (display pesada)", "Inter (texto)"},
		"show":        {"Space Grotesk Bold (display)", "Inter (texto)"},
		"conferencia": {"Fraunces SemiBold (display editorial)", "Source Sans (texto)"},
	}
	p := pares[e.Tipo]
	escala := make([]float64, 0, 6)
	v := 12.0
	for i := 0; i < 6; i++ {
		escala = append(escala, math.Round(v*10)/10)
		v *= 1.333 // razão de quarta perfeita
	}
	return Tipografia{Display: p[0], Texto: p[1], Escala: escala,
		Regra: "display só em títulos e nomes; texto nunca abaixo de 12pt na credencial nem de 28px no post"}
}

func aplicacoes(e Evento) []Aplicacao {
	cred := e.Publico + e.Publico/10 + 20 // margem de 10% + equipe
	return []Aplicacao{
		{"Credencial com cordão", "85×54 mm, frente e verso", cred, 14, "credencial.svg"},
		{"Backdrop de palco", "6×3 m, sangria de 10 cm", 1, 21, "palco.svg"},
		{"Post de anúncio", "1080×1350 px", 3, 30, "post.svg"},
		{"Programa / line-up", "A5 dobrado, 4 páginas", e.Publico / 2, 10, "programa (diagramar)"},
		{"Sinalização", "A3, setas e salas", 12, 7, "sinalizacao (diagramar)"},
		{"Pulseira de acesso", "25×250 mm, cor por setor", e.Publico, 14, "pulseira (gráfica)"},
	}
}

func cronograma(e Evento, apps []Aplicacao) []Etapa {
	dia, _ := time.Parse("2006-01-02", e.Data)
	etapas := []Etapa{}
	for _, a := range apps {
		d := dia.AddDate(0, 0, -a.PrazoDias)
		etapas = append(etapas, Etapa{fmt.Sprintf("D-%d", a.PrazoDias), d.Format("02/01/2006"),
			"fechar arte de " + strings.ToLower(a.Peca)})
	}
	etapas = append(etapas,
		Etapa{"D-2", dia.AddDate(0, 0, -2).Format("02/01/2006"), "conferir credenciais, cordões e pulseiras na mesa de produção"},
		Etapa{"D-0", dia.Format("02/01/2006"), "montar palco, testar backdrop e sinalização"},
		Etapa{"D+1", dia.AddDate(0, 0, 1).Format("02/01/2006"), "post de agradecimento com a mesma paleta e arquivar o sistema"},
	)
	sort.SliceStable(etapas, func(i, j int) bool {
		return etapas[i].Data[6:]+etapas[i].Data[3:5]+etapas[i].Data[:2] < etapas[j].Data[6:]+etapas[j].Data[3:5]+etapas[j].Data[:2]
	})
	return etapas
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func svgs(e Evento, p []Cor) map[string]string {
	pri, sec, ace, noite, papel := p[0].Hex, p[1].Hex, p[2].Hex, p[3].Hex, p[4].Hex
	nome, cidade := esc(e.Nome), esc(e.Cidade)
	return map[string]string{
		"credencial": fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 340 216"><rect width="340" height="216" rx="16" fill="%s"/><rect width="340" height="56" fill="%s"/><circle cx="170" cy="14" r="7" fill="%s"/><text x="24" y="40" font-family="sans-serif" font-size="19" font-weight="700" fill="%s">%s</text><text x="24" y="108" font-family="sans-serif" font-size="26" font-weight="700" fill="%s">NOME DO PARTICIPANTE</text><text x="24" y="140" font-family="sans-serif" font-size="15" fill="%s">%s · %s</text><rect x="24" y="168" width="120" height="22" rx="11" fill="%s"/><text x="38" y="184" font-family="sans-serif" font-size="13" font-weight="700" fill="%s">ACESSO TOTAL</text></svg>`,
			papel, pri, papel, papel, nome, noite, sec, cidade, e.Data, ace, noite),
		"palco": fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 600"><rect width="1200" height="600" fill="%s"/><circle cx="980" cy="110" r="180" fill="%s" opacity="0.55"/><circle cx="150" cy="520" r="150" fill="%s" opacity="0.5"/><text x="600" y="290" text-anchor="middle" font-family="sans-serif" font-size="92" font-weight="800" fill="%s">%s</text><text x="600" y="360" text-anchor="middle" font-family="sans-serif" font-size="34" fill="%s">%s · %s</text></svg>`,
			pri, sec, ace, papel, nome, papel, cidade, e.Data),
		"post": fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1080 1350"><rect width="1080" height="1350" fill="%s"/><rect y="980" width="1080" height="370" fill="%s"/><circle cx="860" cy="240" r="190" fill="%s"/><text x="80" y="560" font-family="sans-serif" font-size="104" font-weight="800" fill="%s">%s</text><text x="80" y="660" font-family="sans-serif" font-size="42" fill="%s">%s</text><text x="80" y="1120" font-family="sans-serif" font-size="52" font-weight="700" fill="%s">%s</text><text x="80" y="1200" font-family="sans-serif" font-size="36" fill="%s">ingressos na bio</text></svg>`,
			papel, pri, ace, noite, nome, sec, cidade, papel, e.Data, papel),
	}
}

// GerarSistema monta o sistema visual completo, determinístico.
func GerarSistema(e Evento) (Sistema, error) {
	if err := Validar(e); err != nil {
		return Sistema{}, err
	}
	p := paleta(e)
	apps := aplicacoes(e)
	s := Sistema{Evento: e, Paleta: p, Tipografia: tipografia(e), Aplicacoes: apps,
		Cronograma: cronograma(e, apps), SVGs: svgs(e, p)}
	s.Resumo = fmt.Sprintf("%s (%s, %d pessoas, %s em %s): primária %s, acento %s, %d aplicações, primeira entrega em %s.",
		e.Nome, e.Tipo, e.Publico, e.Data, e.Cidade, p[0].Hex, p[2].Hex, len(apps), s.Cronograma[0].Data)
	return s, nil
}
