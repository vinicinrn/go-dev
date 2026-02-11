package main

import "fmt"

func main() {
	//INTEIROS int, int8, int16, int32, int64
	var numero int8 = 100
	fmt.Println(numero)

	//uint - unsygned int
	var numero2 uint32 = 1000
	fmt.Println(numero2)

	//alias
	var numero3 int32 = 123456
	fmt.Println(numero3)

	//int32 = rune
	var numero4 rune = 12345
	fmt.Println(numero4)

	//byte = uint
	var numero5 byte = 123
	fmt.Println(numero5)

	var numeroReal float32 = 123.45
	fmt.Println(numeroReal)

	var numeroRealDois float64 = 12333333333333.42
	fmt.Println(numeroRealDois)

	//Strings
	var str string = "texto"
	fmt.Println(str)

	//Como é o char no go?
	char := 'B'
	fmt.Println(char)

	str2 := "Texto2"
	fmt.Println(str2)

	//FIM STRINGS

	var texto string //valor inicial 0 ja que nao declarou
	fmt.Println(texto)

	var texto2 int16 // valor inicial tambem 0 ja que nao declarou
	fmt.Println(texto2)

	var booleano1 bool = true //valor 0 seria o "false"
	fmt.Println(booleano1)

	var erro error //valor 0 aqui é nill
	fmt.Println(erro)
}
