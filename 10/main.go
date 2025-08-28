package main

import (
	"fmt"
)

func main() {

	total := func() int {
		return sum(134, 234, 533, 464, 876, 645, 743, 958) * 2
	}()

	fmt.Println(total)
}

func sum(numeros ...int) int {
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	return total
}
