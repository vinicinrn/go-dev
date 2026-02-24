package main

import "fmt"

func inverterSinal(numero int) int {
	return numero * (-1)
}

func inverterSinalComPonteiro(numero *int) {
	*numero = *numero * (-1)
}

func main() {
	numero := 20
	inverter := inverterSinal(numero)
	fmt.Println(inverter)

	novoNumero := 50
	inverterSinalComPonteiro(&novoNumero)
	fmt.Println(novoNumero)
}
