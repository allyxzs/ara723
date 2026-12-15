package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var saude map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&saude)
	if saude["ok"] != true || saude["agente"] != "ara723" {
		t.Fatalf("health inesperado: %v", saude)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var c Caderneta
	_ = json.NewDecoder(resp.Body).Decode(&c)
	if c.TotalItens != 10 || c.PrincipalMin != 659 {
		t.Fatalf("demo via API: %d dívidas, %d min", c.TotalItens, c.PrincipalMin)
	}
}

func TestPostAnalisarEPagina(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"nome":"x.txt","texto":"// FIXME: quebrado\n"}`))
	if err != nil {
		t.Fatal(err)
	}
	var c Caderneta
	_ = json.NewDecoder(resp.Body).Decode(&c)
	if c.TotalItens != 1 || c.Itens[0].Tipo != "fixme" {
		t.Fatalf("POST analisar inesperado: %+v", c)
	}
	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 8192)
	n, _ := resp.Body.Read(corpo)
	if !strings.Contains(string(corpo[:n]), "Caderneta de fiado") {
		t.Fatal("página sem a caderneta")
	}
}
