package main

import "fmt"

func soma(numeros ...int) int { //recebe de 1 a N INTEIROS
	fmt.Println(numeros)
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	return total
}

func escrever(texto string, numero ...int) {
	for _, numero := range numero {
		fmt.Println(texto, numero)
	}
}

func main() {
	totalSoma := soma(1, 2, 3)
	fmt.Println(totalSoma)

	escrever("A", 1, 2, 3)
}
