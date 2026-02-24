package main

import "fmt"

func calculosMatematicos(n1, n2 int) (soma int, subtracao int) { //parametros () , retorno ()
	soma = n1 + n2
	subtracao = n1 - n2
	return
}

func main() {
	soma, subtracao := calculosMatematicos(4, 3)
	fmt.Println(soma, subtracao)
}
