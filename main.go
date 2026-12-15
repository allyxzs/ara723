package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const ajuda = `ARA 723 — Débito Técnico (mapa do que pagar primeiro)
Uso: ara723 <comando>
  demo                       demo determinística offline
  analisar [caminho]         caderneta de um arquivo ou pasta (padrão: .)
  grafico [arquivo.svg]      gráfico do principal por tipo (demo)
  serve                      interface web em http://127.0.0.1:7230/
  --version | --help
`

func imprimir(c Caderneta) {
	fmt.Printf("%d dívidas em %d arquivo(s) · principal %d min (%.1f h)\n",
		c.TotalItens, c.Arquivos, c.PrincipalMin, c.PrincipalHoras)
	for i, item := range c.Itens {
		fmt.Printf("  %d. [%s] %s (%s:%d) — %d min × juros %d = prioridade %d\n",
			i+1, item.Tipo, item.Descricao, item.Arquivo, item.Linha,
			item.PrincipalMin, item.Juros, item.Prioridade)
	}
	var tipos []string
	for tipo := range c.PorTipo {
		tipos = append(tipos, tipo)
	}
	sort.Strings(tipos)
	fmt.Print("por tipo (min):")
	for _, tipo := range tipos {
		fmt.Printf(" %s=%d", tipo, c.PorTipo[tipo])
	}
	fmt.Println()
}

func main() {
	args := os.Args[1:]
	cmd := "--help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--help", "-h", "ajuda":
		fmt.Print(ajuda)
	case "--version":
		fmt.Println("ara723", versao)
	case "demo":
		fmt.Println("Demo da caderneta (exemplo/ da mercearia):")
		imprimir(Demo())
	case "analisar":
		caminho := "."
		if len(args) > 1 {
			caminho = args[1]
		}
		c, err := AnalisarCaminho(caminho)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(2)
		}
		imprimir(c)
	case "grafico":
		destino := filepath.Join("assets", "grafico.svg")
		if len(args) > 1 {
			destino = args[1]
		}
		if dir := filepath.Dir(destino); dir != "." {
			_ = os.MkdirAll(dir, 0o755)
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG(Demo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(2)
		}
		fmt.Println("grafico escrito em", destino)
	case "serve":
		if err := servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(2)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n%s", cmd, ajuda)
		os.Exit(2)
	}
}
