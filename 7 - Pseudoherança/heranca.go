package main

import "fmt"

type pessoa struct {
	nome      string
	sobrenome string
	idade     uint8
	altura    uint8
}

type estudante struct {
	pessoa    //pega os campos do struct PESSOA
	curso     string
	faculdade string
}

func main() {
	fmt.Println("Herança só que não")

	p1 := pessoa{
		nome:      "Davi",
		sobrenome: "Bob",
		idade:     18,
		altura:    178,
	}
	fmt.Println(p1)

	e1 := estudante{
		pessoa:    p1,
		curso:     "ADS",
		faculdade: "IFB"}
	fmt.Println(e1.nome)

}
