package main

import (
	"fmt"
	"reflect"
)

func main() {
	fmt.Println("Arrays")

	var array1 [5]string
	array1[0] = "Posição 1"
	fmt.Println(array1)

	array2 := [5]string{
		"Posição 1",
		"Posição 2",
		"Posição 3",
		"Posição 4",
		"Posição 5",
	}

	array3 := [...]int{1, 2, 3, 4, 5} //os 3 pontos basicamente diz pra FIXAR o tamanho
	fmt.Println(array3)
	fmt.Println(array2)

	fmt.Println("SLICE")
	slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(slice)

	fmt.Println(reflect.TypeOf(slice))
	fmt.Println(reflect.TypeOf(array3))

	slice = append(slice, 20) //append permite adicionar + um elemento no slice
	fmt.Println(slice)

}
