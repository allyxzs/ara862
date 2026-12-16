package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const PortaPadrao = 8620

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara862", "porta": PortaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := GerarSistema(EventoDemo())
		escreverJSON(w, s)
	})
	mux.HandleFunc("/api/sistema", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		var e Evento
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&e); err != nil {
			erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
			return
		}
		s, err := GerarSistema(e)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		escreverJSON(w, s)
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, codigo int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]string{"erro": msg})
}

func Servir(porta int) error {
	fmt.Printf("ARA 862 · Identidade de Eventos em http://127.0.0.1:%d (só local)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
