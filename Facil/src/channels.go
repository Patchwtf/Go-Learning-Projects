package main

import "fmt"

func message(msg string, c chan string) {
	c <- msg
}

func main() {
	c := make(chan string, 2)
	c <- "Mensaje 1"
	c <- "Mensaje 2"

	fmt.Println(len(c), cap(c)) // Imprime la cantidad de elementos en el canal

	//Range y close

	close(c)

	//c <- "Mensaje 3" // No se puede enviar a un canal cerrado

	for msg := range c {
		fmt.Println(msg)
	}

	//Select

	email1 := make(chan string)
	email2 := make(chan string)

	go message("Canal 1", email1)
	go message("Canal 2", email2)

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-email1:
			fmt.Println("Recibido mail 1:", msg1)
		case msg2 := <-email2:
			fmt.Println("Recibido mail 2:", msg2)
		}
	}
}
