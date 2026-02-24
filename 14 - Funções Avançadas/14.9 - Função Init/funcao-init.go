package main

import "fmt"

var n int

func init() {
	fmt.Println("init")
	n = 10
}

func main() {
	fmt.Println(n)
}
