package main

import "fmt"

func main() {
	//STRINGS
	var variavel1 string = "variavel 1"
	//DECLARACAO IMPLÍCITA -- inferência de tipo
	variavel2 := "variavel2"

	fmt.Println(variavel1)
	fmt.Println(variavel2)

	var (
		variavel3 string = "lalalal"
		variavel4 string = "lalalala"
	)
	fmt.Println(variavel3, variavel4)

	variavel5, variavel6 := "variavel5", "variavel6"
	fmt.Println(variavel5, variavel6)

	//inverte dessa forma
	variavel5, variavel6 = variavel6, variavel5
	fmt.Println(variavel5, variavel6)
}
