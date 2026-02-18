package main

import "fmt"

func main() {
	fmt.Println("Ponteiros")

	var variavel int = 10
	var variavelDois int = variavel

	fmt.Println(variavel, variavelDois)

	variavel++
	fmt.Println(variavel, variavelDois)

	//PONTEIRO É UMA REFERÊNCIA DE MEMÓRIA
	var variavel3 int = 0
	var ponteiro *int

	variavel3 = 100
	ponteiro = &variavel3 //aqui voce ver o endereço de memória

	fmt.Println(variavel3, ponteiro) //referenciado

	variavel3 = 150
	fmt.Println(variavel3, *ponteiro) //para desreferenciar usa o *
}
