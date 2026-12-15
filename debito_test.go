package main

import (
	"strings"
	"testing"
)

func TestDemoValores(t *testing.T) {
	c := Demo()
	if c.TotalItens != 10 || c.PrincipalMin != 659 {
		t.Fatalf("demo: %d dívidas, %d min; esperado 10 e 659", c.TotalItens, c.PrincipalMin)
	}
	if c.Itens[0].Prioridade != 480 {
		t.Fatalf("topo da caderneta: prioridade %d, esperado 480", c.Itens[0].Prioridade)
	}
	if c.PorTipo["todo"] != 90 || c.PorTipo["hack"] != 90 {
		t.Fatalf("por tipo inesperado: %v", c.PorTipo)
	}
}

func TestMarcadoresPrioridade(t *testing.T) {
	itens := AnalisarTexto("a.txt", "// TODO: depois\n// HACK: gambiarra\n")
	if len(itens) != 2 {
		t.Fatalf("esperado 2 itens, veio %d", len(itens))
	}
	c := FecharCaderneta(itens, 1)
	if c.Itens[0].Tipo != "hack" {
		t.Fatalf("HACK deveria pagar primeiro, veio %s", c.Itens[0].Tipo)
	}
}

func TestCodigoLimpoSemDivida(t *testing.T) {
	itens := AnalisarTexto("a.txt", "func Somar(a, b int) int {\n\treturn a + b\n}\n")
	if len(itens) != 0 {
		t.Fatalf("código limpo com dívida: %v", itens)
	}
}

func TestDuplicacao(t *testing.T) {
	texto := strings.Repeat("registrar(total)\n", 4)
	itens := AnalisarTexto("a.txt", texto)
	if len(itens) != 1 || itens[0].Tipo != "duplicacao" || itens[0].PrincipalMin != 60 {
		t.Fatalf("duplicação inesperada: %v", itens)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG(Demo()) != GraficoSVG(Demo()) {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(GraficoSVG(Demo()), "principal 659 min") {
		t.Fatal("gráfico sem o principal da demo")
	}
}

func TestAnalisarCaminhoExemplo(t *testing.T) {
	c, err := AnalisarCaminho("exemplo")
	if err != nil {
		t.Fatal(err)
	}
	if c.Arquivos != 2 || c.TotalItens != 10 {
		t.Fatalf("exemplo: %d arquivos, %d dívidas", c.Arquivos, c.TotalItens)
	}
}
