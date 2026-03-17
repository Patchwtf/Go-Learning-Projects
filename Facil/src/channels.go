package main

import (
	"fmt"
	"time"
)

func say(texto string, c chan string) {
	c <- texto
	time.Sleep(1 * time.Second)
	fmt.Println("Adios! ")
}

func main() {
	c := make(chan string)

	fmt.Println("Hola")
	fmt.Println("Antes")
	go say("Mundo!", c)
	fmt.Println(<-c)
	fmt.Println("Después")
}
