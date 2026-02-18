package main

import "fmt"

func main() {

	usuario := map[string]string{ //ambos dados precisam ser do mesmo tipo
		"nome":      "Pedro",
		"sobrenome": "Alberto",
	}

	fmt.Println(usuario["nome"])

	usuario2 := map[string]map[string]string{ //map[Key]Value
		"nome": {
			"primeiro": "Pedro",
			"último":   "Alberto",
		},
		"curso": {
			"nome":   "ADS",
			"campus": "Asa Norte",
		},
	}

	fmt.Println(usuario2)
	delete(usuario2, "nome")
	fmt.Println(usuario2)

	usuario2["signo"] = map[string]string{
		"primeiro": "Touro",
	}
	fmt.Println(usuario2)
}
