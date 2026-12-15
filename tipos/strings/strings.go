package main

import "fmt"

func main() {
	fmt.Println("Vida longa e próspera")

	fmt.Println(`Aqui posso escrever
múltiplas linhas
de códigos!`)

	fmt.Println("Barbara tem", len("Barbara"), "letras")

	fmt.Println("Barbara"[0]) // 66
	fmt.Println("Barbara"[1]) // 97
	// Dessa forma é acessado o byte (uint8) que representa a string

	fmt.Println(string("Barbara"[0])) // B
}