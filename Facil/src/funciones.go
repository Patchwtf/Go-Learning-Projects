package main

import "fmt"

func unaVariable(nombre string) {
	fmt.Println("Hola " + nombre)
}

func dosVariables(nombre string, edad int) {
	fmt.Printf("Hola %s, tienes %d años\n", nombre, edad)
}

func retornaValor(a int, b int) int {
	return a + b
}

func retornaDosValores(a, b int) (int, int) {
	return a + b, a * b
}

func funciones() {

	unaVariable("Juan")

	dosVariables("María", 30)

	suma := retornaValor(5, 10)
	fmt.Printf("La suma es: %d\n", suma)

	suma, producto := retornaDosValores(5, 10)
	fmt.Printf("La suma es: %d y el producto es: %d\n", suma, producto)
}
