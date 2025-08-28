package main

import "fmt"

// PONTEIROS c/ STRUCTS

type Conta struct {
	saldo int
}

// O que eu retornar já vai ser apontado na memória
// Muito usado
func NewAccount() *Conta {
	return &Conta{
		saldo: 0,
	}
}

func (c *Conta) simular(valor int) int {
	c.saldo += valor
	fmt.Printf("saldo: %v\n", c.saldo)
	return c.saldo
}

func main() {
	wagner := Conta{
		saldo: 1500,
	}
	wagner.simular(200)

	fmt.Printf("O saldo é de %v\n", wagner.saldo)
}
