package main

// PONTEIROS

func main() {

	a := 10
	var ponteiro *int = &a
	*ponteiro = 20
	println(a)

	b := &a
	println(*b)

	*b = 30

	println(a)
}
