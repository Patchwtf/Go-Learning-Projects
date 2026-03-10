package main

//import "fmt"

import (
	"fmt"

	"github.com/fatih/color"
)

func main() {
	//Saludo inicial
	fmt.Println("Hola mundo")

	color.Cyan("Hola mundo en azul!")

	//Constantes
	const pi float64 = 3.14
	const pi2 = 3.141516

	fmt.Println("Pi", pi)
	fmt.Println("Pi2", pi)

	//Declaración de variables enteras
	base := 12
	var altura int = 14
	var area int

	fmt.Println(base, altura, area)

	//Zero Values
	var a int
	var b float64
	var c string
	var d bool

	fmt.Println(a, b, c, d)

	//Ejercicio: Calcular area

	areaCuadrado := base * altura

	fmt.Println("El area del cuadrado es:", areaCuadrado)

	//Operaciones Logicas

	esVerdadero := (5 > 1) && (4 > 2)
	esFalso := (5 > 1) || (2 > 4)

	color.Red("Primero es", esVerdadero)
	color.Green("\nSegundo es", esFalso)
	fmt.Println("\n", esVerdadero)
}
