package mypackages

import "fmt"

// PcPublic con acceso publico

type PcPublic struct {
	Brand string
	Ram   int
	uuid  string
}

type pcPrivate struct {
	brand string
	ram   int
}

func PrintMessage() {
	fmt.Println("Hola desde otro paquete")
}
