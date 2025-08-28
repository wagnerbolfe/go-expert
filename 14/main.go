package main

// PONTEIROS

func soma(a, b *int) int {
	*a = 50
	*b = 25
	return *a + *b
}

func main() {
	minhaVar1 := 10
	minhaVar2 := 20

	println(soma(&minhaVar1, &minhaVar2))
}
