package main

import (
	"fmt"
	"miPaquete/mypackages"
)

func main() {
	myPc1 := mypackages.PcPublic{Brand: "Dell", Ram: 16}

	var myPc2 mypackages.PcPublic
	myPc2.Brand = "HP"
	myPc2.Ram = 8

	fmt.Println(myPc1, "\t", myPc2)

	mypackages.PrintMessage()
}
