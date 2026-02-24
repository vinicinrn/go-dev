package main

import "fmt"

type usuario struct {
	nome  string
	idade uint8
}

// CÓPIA
func (u usuario) salvar() { //o que significa? TODOS OS USUARIOS TEM O MÉTODO SALVAR
	fmt.Printf("Salvando o usuário %s no banco de dados\n", u.nome)
}

func (u usuario) maiorIdade() bool { //CÓPIA
	return u.idade >= 18
}

func (u *usuario) fazerAniversario() { //Referência pois utiliza ponteiro
	u.idade++
}

func main() {
	usuario1 := usuario{nome: "Vinicius", idade: 26}
	usuario1.salvar()

	usuario2 := usuario{nome: "Jabuti", idade: 18}
	usuario2.maiorIdade()

	usuario2.fazerAniversario()
	fmt.Println(usuario2)
}
