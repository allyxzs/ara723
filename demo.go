package main

import _ "embed"

//go:embed exemplo/pedidos.txt
var exemploPedidos string

//go:embed exemplo/estoque.txt
var exemploEstoque string

// Demo determinística e offline: a caderneta da mercearia de exemplo,
// incluindo a dívida "sem testes" que uma pasta sem testes teria.
func Demo() Caderneta {
	var itens []Item
	itens = append(itens, AnalisarTexto("exemplo/pedidos.txt", exemploPedidos)...)
	itens = append(itens, AnalisarTexto("exemplo/estoque.txt", exemploEstoque)...)
	itens = append(itens, novoItem("exemplo/", 0, "sem-testes",
		"nenhum arquivo de teste na pasta", 120, 4))
	return FecharCaderneta(itens, 2)
}
