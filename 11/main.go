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

func main() {

	wagner := Cliente{
		Nome:  "Wagner",
		Idade: 35,
		Ativo: true,
	}

	wagner.Ativo = false

	wagner.Cidade = "Caxias do Sul"
	wagner.Estado = "RS"

	fmt.Printf("Nome: %s, Idade: %d, Ativo: %t, Cidade: %s, Estado: %s\n", wagner.Nome, wagner.Idade, wagner.Ativo, wagner.Cidade, wagner.Estado)

}
