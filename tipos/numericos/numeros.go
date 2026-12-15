package main

import "fmt"

func main() {
	fmt.Println("1 + 1 =", 1 + 1)

	fmt.Println("1 + 2.5 =", 1 + 2.5)

	fmt.Println("10 / 3 =", 10 / 3)
	// Inteiro dividido por inteiro dá inteiro: a parte decimal é descartada

	fmt.Println("10 / 3.0 =", 10 / 3.0)
	// Com um número decimal (3.0), o resultado também é decimal

	fmt.Println("100 * 0.75 =", 100 * 0.75)

	fmt.Println("5 % 3 =", 5 % 3)

	fmt.Printf("O tipo da operação 100 * 0.75 é = %T", 100 * 0.75)
	// Imprime só o tipo: float64
}

