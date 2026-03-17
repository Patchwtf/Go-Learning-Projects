package main

import "fmt"

type pc struct {
	ram   int
	disk  int
	brand string
}

func (myPc pc) ping() {
	fmt.Println(myPc.brand, "Pong")
}

func (myPc *pc) duplicateRam() {
	myPc.ram *= 2
}

func (myPc pc) String() string {
	return fmt.Sprintf("La pc %s tiene %d GB de RAM y %d GB de disco\n", myPc.brand, myPc.ram, myPc.disk)
}

func main() {

	a := 50
	b := &a // b es un puntero que apunta a la dirección de a

	fmt.Println(a)
	fmt.Println(b)  // Imprime la dirección de a
	fmt.Println(*b) // Imprime el valor al que apunta b, que es el valor de a

	*b = 100 // Cambia el valor al que apunta b, lo que también cambia el valor de a

	fmt.Println(a)

	myPc := pc{ram: 16, disk: 512, brand: "Dell"}
	fmt.Println(myPc)
	myPc.ping()
	myPc.duplicateRam()
	fmt.Println(myPc)
	myPc.duplicateRam()
	fmt.Println(myPc)
}
