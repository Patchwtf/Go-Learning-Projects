package main

import (
	"fmt"
	"log"
	"strconv"
)

func main() {
	//for clasico
	for i := 0; i < 10; i++ {
		fmt.Printf("Iteración %d\n", i+1)
	}

	//for while
	contador := 0
	for contador < 5 {
		fmt.Printf("Contador: %d\n", contador)
		contador++
	}

	//for range
	nombres := []string{"Juan", "María", "Pedro"}
	for index, nombre := range nombres {
		fmt.Printf("Índice: %d, Nombre: %s\n", index, nombre)
	}

	//for infinito
	// for {
	// 	fmt.Println("Este ciclo es infinito")
	// }

	//convertir texto a numero
	texto := "12a3"
	numero, err := strconv.Atoi(texto)
	if err != nil {
		log.Fatalf("Error al convertir: %v\n", err)
	} else {
		fmt.Printf("El número es: %d\n", numero)
	}
}
