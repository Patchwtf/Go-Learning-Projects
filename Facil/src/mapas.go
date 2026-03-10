package main

import "fmt"

func main() {
	m := make(map[string]int)

	m["Juan"] = 30
	m["María"] = 25

	fmt.Println(m)

	for indice, nombre := range m {
		fmt.Printf("Índice: %s, Nombre: %d\n", indice, nombre)
	}

	value, ok := m["Juan"]
	fmt.Printf("El valor de Juan es: %d\t%b\n", value, ok)
}
