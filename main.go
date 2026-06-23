package main

import (
	"fmt"

	catService "github.com/Justin-K-Ellis/cat-simulator.go/cat-service"
	lib "github.com/Justin-K-Ellis/cat-simulator.go/lib"
)

func main() {
	fmt.Println("Weclome to Cat Simulator (Go Edition).")
	fmt.Println("First, tell me about your cat.")

	var name string = lib.ReadLine("Name: ")
	var color string = lib.ReadLine("Color: ")
	var sex string = lib.ReadLine("Sex: ")

	cat := catService.Create(name, color, sex)
	fmt.Printf("%v the cat created!\n", cat.Name)

	catService.Feed(&cat)
	description := catService.Describe(&cat)
	fmt.Println(description)
}
