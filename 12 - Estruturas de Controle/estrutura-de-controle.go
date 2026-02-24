package main

import "fmt"

func diasDaSemana(numero int) string {
	switch numero {
	case 1:
		return "Domingo"
	case 2:
		return "Segunda-Feira"
	case 3:
		return "Terça-Feira"
	case 4:
		return "Quarta-Feira"
	case 5:
		return "Sexta-Feira"
	case 6:
		return "Sábado"
	default:
		return "Nenhum dia correspondente"
	}
}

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

	dia := diasDaSemana(200)
	fmt.Println(dia)

}
