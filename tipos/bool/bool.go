package main

import "fmt"

func main() {
	fmt.Println(true)
	fmt.Println(false)
	fmt.Println("True && true =", true && true)
	fmt.Println("True && false =", true && false)
	fmt.Println("False && true =", false && true)
	fmt.Println("False && false =", false && false)

	fmt.Println("True || true =", true || true)
	fmt.Println("True || false =", true || false)
	fmt.Println("False || true =", false || true)
	fmt.Println("False || false =", false || false)
}