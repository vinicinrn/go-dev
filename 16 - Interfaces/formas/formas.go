package main

import (
	"fmt"
	"math"
)

type rectangle struct {
	altura  float64
	largura float64
}

type circle struct {
	raio float64
}

type geometry interface {
	area() float64
}

func (r rectangle) area() float64 {
	return r.altura * r.largura
}

func (c circle) area() float64 {
	return math.Pi * (c.raio * c.raio)
}

func escreverArea(g geometry) {
	fmt.Printf("Area da geometria é %.2f\n", g.area())
}

func main() {
	retangulo := rectangle{10, 15}
	escreverArea(retangulo)

	circulo := circle{10}
	escreverArea(circulo)

}
