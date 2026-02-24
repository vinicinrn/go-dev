package main

import (
	"fmt"
	"time"
)

func main() {
	i := 0
	for i < 5 {
		i++
		fmt.Println("Incrementando i")
		time.Sleep(time.Second)
	}
	fmt.Println(i)

	for k := 0; k < 3; k++ {
		fmt.Println("Incrementando k", k)
		time.Sleep(time.Second)
	}

	nome := [3]string{"Morango", "Banana", "Abacaxi"}
	for indice, valor := range nome {
		fmt.Println(indice, valor)
	}
	//ou
	for _, valor := range nome {
		fmt.Println(valor)
	}

	//buscar letra por letra
	for indice, letra := range "PALAVRA" {
		fmt.Println(indice, string(letra))
	}

	usuario := map[string]string{
		"nome":      "Leo",
		"sobrenome": "Abacaxi",
	}
	for chave, valor := range usuario {
		fmt.Println(chave, valor)
	}

	type usuarioStruct struct {
		nome      string
		sobrenome string
	}

	usuario2 := usuarioStruct{
		nome:      "Zé",
		sobrenome: "Banana",
	}

	fmt.Println(usuario2)

	//O range funciona apenas com arrays, slices, maps, channels e strings.

	//for _, valor := range usuario2 {
	//	fmt.Println(valor)
	//}
}
