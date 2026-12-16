package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var v map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &v) != nil || v["ok"] != true || v["agente"] != "ara862" || v["porta"] != float64(8620) {
		t.Fatalf("health inesperado: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Festival Aurora") {
		t.Fatalf("demo api: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSistemaPOST(t *testing.T) {
	corpo := `{"nome":"Festa Junina do Bairro","tipo":"festa","publico":300,"data":"2026-06-13","cidade":"Goiânia","clima":"tropical"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/sistema", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "credencial") {
		t.Fatalf("POST sistema: %d %s", rec.Code, rec.Body.String())
	}
	rec2 := httptest.NewRecorder()
	novoMux().ServeHTTP(rec2, httptest.NewRequest("POST", "/api/sistema", strings.NewReader(`{"nome":""}`)))
	if rec2.Code != http.StatusBadRequest {
		t.Fatalf("POST inválido deveria ser 400, veio %d", rec2.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "mesa de produção") || !strings.Contains(rec.Body.String(), "cordao") {
		t.Fatalf("página inesperada: %d", rec.Code)
	}
}
