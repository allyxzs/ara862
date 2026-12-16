# ARA 862 · Identidade de Eventos

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**A mesa de produção acende: credencial no cordão, paleta na mão, cronograma na prancheta.**

Sistema visual completo para festas, shows e conferências — 100% local e
privado (Go, só biblioteca padrão, zero dependências, sem nuvem). A partir de
nome, tipo, público, data, cidade e clima visual, o agente gera paleta
determinística com contraste WCAG calculado, par tipográfico com escala,
lista de aplicações com medidas e quantidades, cronograma de peças de D-30 a
D+1 e os SVGs prontos de credencial, backdrop de palco e post de anúncio.

![print da mesa de produção](assets/print.png)

![paleta e cronograma da demo](assets/grafico.svg)

## O que faz

- **Paleta** de 5 papéis (primária, secundária, acento, noite, papel) derivada
  do nome e do tipo do evento — mesmo evento, mesma paleta, sempre — com o
  contraste de cada cor sobre o papel calculado pela fórmula WCAG.
- **Tipografia**: par display + texto por tipo de evento e escala modular de
  quarta perfeita (12→50,6 pt), com regra de tamanho mínimo.
- **Aplicações**: credencial 85×54 mm (público + 10% + equipe), backdrop de
  palco 6×3 m, post 1080×1350, programa, sinalização e pulseiras, cada uma
  com prazo em dias antes do evento.
- **Cronograma de peças** com datas reais calculadas a partir da data do
  evento, do post de anúncio (D-30) ao agradecimento (D+1).
- **SVGs gerados por código** de credencial, palco e post já com a paleta e
  os dados do evento (nome escapado, pronto para abrir no navegador/editor).

## Exemplo conferido (demo fixa e offline)

```text
ARA 862 · Identidade de Eventos — mesa de produção (demo fixa, offline)
Festival Aurora (show, 800 pessoas, 2026-12-20 em Curitiba): primária #661EB8, acento #93EE2B, 6 aplicações, primeira entrega em 20/11/2026.

Paleta:
  Primária    #661EB8  contraste sobre papel 7.70:1  — fundo do palco e capa do post
  Secundária  #D629B9  contraste sobre papel 3.86:1  — cordão da credencial e faixas
  Acento      #93EE2B  contraste sobre papel 1.30:1  — chamadas, selos e horário
  Noite       #231434  contraste sobre papel 15.41:1  — texto sobre papel e rodapés
  Papel       #F5F1F8  contraste sobre papel 1.00:1  — fundo de credencial e programa

Tipografia: Space Grotesk Bold (display) + Inter (texto) (escala 12→50 pt)

Aplicações:
  Credencial com cordão      85×54 mm, frente e verso     x900   fechar D-14
  Backdrop de palco          6×3 m, sangria de 10 cm      x1     fechar D-21
  Post de anúncio            1080×1350 px                 x3     fechar D-30
  Programa / line-up         A5 dobrado, 4 páginas        x400   fechar D-10
  Sinalização                A3, setas e salas            x12    fechar D-7
  Pulseira de acesso         25×250 mm, cor por setor     x800   fechar D-14

Cronograma de peças:
  D-30 20/11/2026  fechar arte de post de anúncio
  D-21 29/11/2026  fechar arte de backdrop de palco
  D-14 06/12/2026  fechar arte de credencial com cordão
  D-14 06/12/2026  fechar arte de pulseira de acesso
  D-10 10/12/2026  fechar arte de programa / line-up
  D-7  13/12/2026  fechar arte de sinalização
  D-2  18/12/2026  conferir credenciais, cordões e pulseiras na mesa de produção
  D-0  20/12/2026  montar palco, testar backdrop e sinalização
  D+1  21/12/2026  post de agradecimento com a mesma paleta e arquivar o sistema

SVGs gerados: credencial.svg, palco.svg, post.svg (comando: sistema exemplo/evento.json --svg pasta)
```

## Como rodar

```sh
./bin/ara862 demo                                   # Festival Aurora
./bin/ara862 sistema exemplo/evento.json            # sistema em JSON
./bin/ara862 sistema exemplo/evento.json --svg saida  # credencial/palco/post .svg
./bin/ara862 grafico assets/grafico.svg             # paleta + cronograma
./bin/ara862 serve                                  # mesa em http://127.0.0.1:8620
make check                                          # testes + diffs
```

Requer Go 1.22+. O lançador `bin/ara862` compila o binário na primeira chamada.

## API local (127.0.0.1:8620)

- `GET /api/health` → `{"ok":true,"agente":"ara862","porta":8620}`
- `GET /api/demo` → sistema completo do Festival Aurora
- `POST /api/sistema` com `{"nome","tipo","publico","data","cidade","clima"}`
  → paleta, tipografia, aplicações, cronograma e SVGs

## Testes

`go test ./...` cobre paleta determinística, contraste WCAG, cronograma e
quantidades, escape dos SVGs, validação, demo/gráfico determinísticos e o
servidor (health/demo/POST/página). `make check` ainda confere o gráfico
byte a byte e roda a demo e o exemplo.

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, sem rede
externa, sem CDN e sem telemetria. Os dados do seu evento não saem da mesa.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
