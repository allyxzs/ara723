// ARA 723 — Débito Técnico.
// A caderneta de fiado do código: cada dívida entra com principal
// (minutos estimados para pagar), juros (risco de deixar para depois,
// 1–5) e prioridade = principal × juros. O mapa diz o que pagar
// primeiro. Só stdlib, tudo local.
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const versao = "1.0.0"
const porta = 7230

type Item struct {
	Arquivo      string `json:"arquivo"`
	Linha        int    `json:"linha"`
	Tipo         string `json:"tipo"`
	Descricao    string `json:"descricao"`
	PrincipalMin int    `json:"principal_min"`
	Juros        int    `json:"juros"`
	Prioridade   int    `json:"prioridade"`
}

type Caderneta struct {
	Itens          []Item         `json:"itens"`
	TotalItens     int            `json:"total_itens"`
	PrincipalMin   int            `json:"principal_min"`
	PrincipalHoras float64        `json:"principal_horas"`
	PorTipo        map[string]int `json:"por_tipo_min"`
	Arquivos       int            `json:"arquivos"`
}

var marcadores = []struct {
	tipo      string
	principal int
	juros     int
}{
	{"HACK", 90, 5},
	{"FIXME", 60, 4},
	{"XXX", 45, 3},
	{"TODO", 30, 2},
}

var reFuncao = regexp.MustCompile(`^\s*(?:pub\s+)?(?:async\s+)?(?:func|def|fn|function)\s+([A-Za-z_]\w*)`)
var reDecisao = regexp.MustCompile(`\b(if|for|while|switch|case|elif|catch)\b`)

func novoItem(arquivo string, linha int, tipo, descricao string, principal, juros int) Item {
	return Item{Arquivo: arquivo, Linha: linha, Tipo: tipo, Descricao: descricao,
		PrincipalMin: principal, Juros: juros, Prioridade: principal * juros}
}

// AnalisarTexto lança na caderneta as dívidas de um arquivo.
func AnalisarTexto(nome, texto string) []Item {
	linhas := strings.Split(texto, "\n")
	var itens []Item
	for i, linha := range linhas {
		for _, m := range marcadores {
			if strings.Contains(linha, m.tipo) {
				desc := strings.TrimSpace(strings.TrimLeft(linha, "/# \t"))
				itens = append(itens, novoItem(nome, i+1, strings.ToLower(m.tipo), desc, m.principal, m.juros))
				break
			}
		}
	}
	// funções longas e complexas
	type funcao struct {
		nome       string
		inicio     int
		linhas     int
		complexida int
	}
	var funcoes []funcao
	for i, linha := range linhas {
		if m := reFuncao.FindStringSubmatch(linha); m != nil {
			funcoes = append(funcoes, funcao{nome: m[1], inicio: i + 1, complexida: 1})
		}
	}
	for idx := range funcoes {
		fim := len(linhas)
		if idx+1 < len(funcoes) {
			fim = funcoes[idx+1].inicio - 1
		}
		for _, linha := range linhas[funcoes[idx].inicio-1 : fim] {
			if strings.TrimSpace(linha) != "" {
				funcoes[idx].linhas++
			}
			funcoes[idx].complexida += len(reDecisao.FindAllString(linha, -1))
			funcoes[idx].complexida += strings.Count(linha, "&&") + strings.Count(linha, "||")
		}
		f := funcoes[idx]
		if f.linhas > 30 {
			itens = append(itens, novoItem(nome, f.inicio, "funcao-longa",
				"função "+f.nome+" com "+itoa(f.linhas)+" linhas", f.linhas*2, 3))
		}
		if f.complexida > 12 {
			itens = append(itens, novoItem(nome, f.inicio, "complexidade",
				"função "+f.nome+" com complexidade "+itoa(f.complexida), 120, 4))
		}
	}
	// duplicação: linhas iguais (além da primeira) agrupadas
	contagem := map[string]int{}
	primeira := map[string]int{}
	for i, linha := range linhas {
		t := strings.TrimSpace(linha)
		if len(t) > 12 {
			if _, ok := primeira[t]; !ok {
				primeira[t] = i + 1
			}
			contagem[t]++
		}
	}
	var duplicadas []string
	for t, n := range contagem {
		if n > 1 {
			duplicadas = append(duplicadas, t)
		}
	}
	sort.Strings(duplicadas)
	for _, t := range duplicadas {
		extra := contagem[t] - 1
		itens = append(itens, novoItem(nome, primeira[t], "duplicacao",
			"linha repetida "+itoa(contagem[t])+"×: "+t, 20*extra, 2))
	}
	if len(linhas) > 400 {
		itens = append(itens, novoItem(nome, 1, "arquivo-longo",
			"arquivo com "+itoa(len(linhas))+" linhas", 180, 3))
	}
	return itens
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digitos []byte
	for n > 0 {
		digitos = append([]byte{byte('0' + n%10)}, digitos...)
		n /= 10
	}
	if neg {
		return "-" + string(digitos)
	}
	return string(digitos)
}

// FecharCaderneta ordena por prioridade (pagar primeiro no topo) e soma.
func FecharCaderneta(itens []Item, arquivos int) Caderneta {
	sort.SliceStable(itens, func(i, j int) bool {
		if itens[i].Prioridade != itens[j].Prioridade {
			return itens[i].Prioridade > itens[j].Prioridade
		}
		if itens[i].Arquivo != itens[j].Arquivo {
			return itens[i].Arquivo < itens[j].Arquivo
		}
		return itens[i].Linha < itens[j].Linha
	})
	c := Caderneta{Itens: itens, TotalItens: len(itens), PorTipo: map[string]int{}, Arquivos: arquivos}
	for _, item := range itens {
		c.PrincipalMin += item.PrincipalMin
		c.PorTipo[item.Tipo] += item.PrincipalMin
	}
	c.PrincipalHoras = float64(c.PrincipalMin) / 60.0
	if c.Itens == nil {
		c.Itens = []Item{}
	}
	return c
}

var extensoesCodigo = map[string]bool{
	".go": true, ".py": true, ".rs": true, ".ts": true, ".js": true,
	".txt": true, ".java": true, ".c": true, ".cpp": true, ".rb": true,
}

// AnalisarCaminho varre um arquivo ou pasta (recursivo, sem seguir
// pastas ocultas nem node_modules/target) e fecha a caderneta.
func AnalisarCaminho(caminho string) (Caderneta, error) {
	info, err := os.Stat(caminho)
	if err != nil {
		return Caderneta{}, err
	}
	var itens []Item
	arquivos := 0
	temTeste := false
	analisarArquivo := func(p string) error {
		dados, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		arquivos++
		base := filepath.Base(p)
		if strings.Contains(base, "_test") || strings.HasPrefix(base, "test_") {
			temTeste = true
		}
		itens = append(itens, AnalisarTexto(p, string(dados))...)
		return nil
	}
	if !info.IsDir() {
		if err := analisarArquivo(caminho); err != nil {
			return Caderneta{}, err
		}
		return FecharCaderneta(itens, arquivos), nil
	}
	err = filepath.Walk(caminho, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			nome := info.Name()
			if strings.HasPrefix(nome, ".") && p != caminho || nome == "node_modules" || nome == "target" {
				return filepath.SkipDir
			}
			return nil
		}
		if extensoesCodigo[strings.ToLower(filepath.Ext(p))] {
			return analisarArquivo(p)
		}
		return nil
	})
	if err != nil {
		return Caderneta{}, err
	}
	if arquivos > 0 && !temTeste {
		itens = append(itens, novoItem(caminho, 0, "sem-testes",
			"nenhum arquivo de teste na pasta", 120, 4))
	}
	return FecharCaderneta(itens, arquivos), nil
}
