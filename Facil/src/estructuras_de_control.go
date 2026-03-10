package main

import "fmt"

func main() {
	//Defer | ejecutara al ultimo la función que cuente con dicho elemento
	defer fmt.Println("Hello")
	fmt.Println("World!")

	//Continue y break | Controlan el flujo de un ciclo
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue //Salta a la siguiente iteración
		}
		if i == 7 {
			break //Termina el ciclo
		}
		fmt.Println(i)
	}
}
