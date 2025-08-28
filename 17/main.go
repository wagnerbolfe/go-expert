package main

import "fmt"

//TYPE ASSERTATION

func main() {
	var minhaVar1 interface{} = "Wagner Bolfe"
	var minhaVar2 interface{} = 10

	//println(minhaVar) //(0x249a6a0,0x24a73e8)
	println(minhaVar1.(string)) //Wagner Bolfe

	res, ok := minhaVar1.(int)
	fmt.Printf("O valor de res é %v, e o valor de ok é %v\n", res, ok)

	res, ok = minhaVar2.(int)
	fmt.Printf("O valor de res é %v, e o valor de ok é %v\n", res, ok)

	//res2 := minhaVar1.(int) //Vai dar panic pois não tem o ok para retornar
	//fmt.Printf("O valor de res2 é %v", res2)
}
