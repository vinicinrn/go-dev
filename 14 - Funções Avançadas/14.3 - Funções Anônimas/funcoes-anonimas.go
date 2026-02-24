package main

import "fmt"

func main() {

	//COMO DECLARAR FUNC ANONIMA
	retorno := func(texto string) string {
		return fmt.Sprintf("Recebido -> %s %d", texto)
	}("Passando Parâmetro")

	fmt.Println(retorno)
}
