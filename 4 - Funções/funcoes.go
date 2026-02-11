package main

import "fmt"

func somar(n1 int8, n2 int8) int8 {
	return n1 + n2
}

//as funções no GO podem ter mais de um retorno (????)

func calculosMatematicos(n1, n2 int8) /* tipo de retorno */ (int8, int8) {
	soma := n1 + n2
	subtracao := n1 - n2
	return soma, subtracao
}

func main() {
	soma := somar(10, 20)
	fmt.Println(soma)

	var f = func(txt string) string {
		fmt.Println(txt)
		return txt
	}

	resultado := f("teste")
	fmt.Println(resultado)

	//que doidera
	resultadoSoma, resultadoSubtracao := calculosMatematicos(15, 10)
	fmt.Println(resultadoSoma, resultadoSubtracao)

	//como ignorar um retorno?
	resultadoSoma2, _ := calculosMatematicos(15, 10)
	fmt.Println(resultadoSoma2)
}
