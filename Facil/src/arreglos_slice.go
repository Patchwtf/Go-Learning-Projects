package main

import "fmt"

func main() {

	//Array - inmutable | tamaño fijo
	var array [4]int
	array[0] = 1
	array[1] = 2
	array[2] = 3

	fmt.Println("Array:", array, "Longitud:", len(array), "Capacidad:", cap(array))

	//Slice - mutable | tamaño dinámico
	slice := []int{1, 2, 3, 4}
	slice = append(slice, 1)

	fmt.Println("Slice:", slice, "Longitud:", len(slice), "Capacidad:", cap(slice))

	fmt.Println("Slice[3]:", slice[3])     //Subslice
	fmt.Println("Slice[:4]:", slice[:4])   //Subslice
	fmt.Println("Slice[0:2]:", slice[0:2]) //Subslice

	//Juntar listas
	slice2 := []int{5, 6, 7}
	slice = append(slice, slice2...)
	fmt.Println("Slice:", slice, "Longitud:", len(slice), "Capacidad:", cap(slice))
}
