package main

import "fmt"

func funcao1() {
	fmt.Println("Função 1")
}

func funcao2() {
	fmt.Println("Função 2")
}

func alunoEstaAprovado(n1, n2 float32) bool {
	defer fmt.Println("Média calculada")
	media := (n1 + n2) / 2
	if media >= 6 {
		fmt.Println("Aprovado")
		return true
	} else {
		fmt.Println("Reprovado")
		return false
	}
}

func main() {
	fmt.Println(alunoEstaAprovado(6, 6))
}
