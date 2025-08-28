package main

import "fmt"

//GENERICS

//func Soma(m map[string]int) int {
//	var soma int
//	for _, v := range m {
//		soma += v
//	}
//	return soma
//}

type MyNumber int

// o ~ difere o int do Number para o int do MyNumber
type Number interface {
	~int | float64
}

func Soma[T Number](m map[string]T) T {
	var soma T
	for _, v := range m {
		soma += v
	}
	return soma
}

func Compara[T comparable](a T, b T) bool {
	if a == b {
		return true
	}
	return false
}

func main() {
	m := map[string]int{"Wagner": 3000, "Pedro": 2000, "Ana": 1500}
	m2 := map[string]float64{"Wagner": 3000.2, "Pedro": 2000.3, "Ana": 1500.1}

	m3 := map[string]MyNumber{"Wagner": 3000, "Pedro": 2000, "Ana": 1500}

	fmt.Println(Soma(m))
	fmt.Println(Soma(m2))
	fmt.Println(Soma(m3))

	println(Compara(20, 10.30))
}
