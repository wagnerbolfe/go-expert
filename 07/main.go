package main

import "fmt"

func main() {
	salarios := map[string]int{
		"Wagner": 3500,
		"João":   2500,
		"Maria":  2000,
	}

	delete(salarios, "Wagner")
	salarios["Wag"] = 5500

	//sal := make(map[string]int)
	//sal1 := map[string]int{}

	for nome, salario := range salarios {
		fmt.Printf("O salário de %s é %d\n", nome, salario)
	}

	for _, salario := range salarios {
		fmt.Printf("O salário é %d\n", salario)
	}
}
