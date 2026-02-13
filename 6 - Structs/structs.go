package main

import "fmt"

type usuario struct {
	nome     string
	idade    uint8
	endereco endereco
}

type endereco struct {
	logradouro string
	numero     uint8
}

func main() {
	fmt.Println("Arquivo structs")

	var u usuario
	u.nome = "Davi"
	u.idade = 18
	fmt.Println(u)

	enderecoExemplo := endereco{
		logradouro: "Rei Pelé",
		numero:     18,
	}

	usuario2 := usuario{
		nome:     "Davi",
		idade:    18,
		endereco: enderecoExemplo,
	}
	fmt.Println(usuario2)

	usuario3 := usuario{
		nome: "Davi",
	}
	fmt.Println(usuario3)
}
