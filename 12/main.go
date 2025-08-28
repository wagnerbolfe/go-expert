package main

import "fmt"

type Endereco struct {
	Rua    string
	Numero int
	Cidade string
	Estado string
}

type Cliente struct {
	Nome  string
	Idade int
	Ativo bool
	Endereco
}

type Pessoa interface {
	Desativar()
}

type Empresa struct {
	Nome string
}

func (e Empresa) Desativar() {

}

func (c Cliente) Desativar() {
	c.Ativo = false
	fmt.Printf("O cliente %s foi desativado\n", c.Nome)
}

func Desativacao(p Pessoa) {
	p.Desativar()
}

func main() {

	wagner := Cliente{
		Nome:  "Wagner",
		Idade: 35,
	}

	Desativacao(wagner)

	wagner.Cidade = "Caxias do Sul"
	wagner.Estado = "RS"

	fmt.Printf("Nome: %s, Idade: %d, Ativo: %t, Cidade: %s, Estado: %s\n", wagner.Nome, wagner.Idade, wagner.Ativo, wagner.Cidade, wagner.Estado)

}
