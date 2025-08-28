package main

import (
	"fmt"
)

const a = "Hello, World!"

type ID int

var b bool = true
var c int = 10
var d string = "Hello, World!"
var e float64 = 1.2
var f ID = 1

func main() {
	fmt.Printf("O tipo de E é %T", d)
}
