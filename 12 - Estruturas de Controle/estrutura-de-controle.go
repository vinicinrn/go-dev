package main

import "fmt"

func main() {
	fmt.Println("Estruturas de Controle")

	numero := 16
	if numero > 15 {
		fmt.Println("É maior")
	} else {
		fmt.Println("Não é maior")
	}

	if outroNumero := numero; outroNumero > 0 {
		fmt.Println("Numero é maior que zero")
	} else {
		fmt.Println("É menor que zero")
	}

}
