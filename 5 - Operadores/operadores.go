package main

import "fmt"

func main() {
	//	+-* / %
	var soma int8 = 1 + 2
	var subtracao int8 = 1 - 2
	var divisao int8 = 10 / 4
	var restoDaDivisao int8 = 10 % 2

	fmt.Println(soma, subtracao, divisao, restoDaDivisao)

	var numero1 int16 = 10
	var numero2 int16 = 25
	var soma2 int16 = numero1 + numero2 //proibido somar tipos diferentes, go é fortemente tipado
	fmt.Println(soma2)

	//ATRIBUIÇÃO
	var variavel1 string = "String"
	variavel2 := "String2"
	fmt.Println(variavel1, variavel2)

	//RELACIONAIS
	fmt.Println(1 > 2)
	fmt.Println(1 >= 2)
	fmt.Println(1 == 2)
	fmt.Println(1 <= 2)
	fmt.Println(1 > 2)
	fmt.Println(1 < 2)
	fmt.Println(1 != 2)

	//LÓGICOS
	fmt.Println(true && true)
	verdadeiro, falso := true, false
	fmt.Println(verdadeiro && falso)
	fmt.Println(verdadeiro || falso)
	fmt.Println(!verdadeiro)
	fmt.Println(!falso)

	//UNÁRIOS
	numero := 10
	numero++
	numero += 15 // mumero = numero +15
	fmt.Println(numero)
	numero--
	numero -= 20
	fmt.Println(numero)

	numero *= 3 // numero = numero * 3
	fmt.Println(numero)

	//TERNARIO
	//texto := numero > 5 ? "Maior que 5"  : "Menor que 5" //nao existe em Go

	if numero > 5 {
		fmt.Println("É maior que 5")
	} else {
		fmt.Println("Não é maior que 5")
	}

}
