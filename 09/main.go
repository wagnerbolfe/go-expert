package main

import (
	"fmt"
)

func main() {
	fmt.Println(sum(134, 234, 533, 464, 876, 645, 743, 958))

}

func sum(numeros ...int) int {
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	return total
}
