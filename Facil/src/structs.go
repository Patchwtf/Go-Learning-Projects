package main

import "fmt"

type car struct {
	brand string
	year  int
}

func main() {

	//Instanciar

	myCar := car{
		brand: "Toyota",
		year:  2020,
	}

	fmt.Printf("Mi coche es un %s del año %d\n", myCar.brand, myCar.year)
	fmt.Println(myCar)

	var otherCar car
	otherCar.brand = "Honda"
	otherCar.year = 2018
	fmt.Printf("Mi otro coche es un %s del año %d\n", otherCar.brand, otherCar.year)
}
