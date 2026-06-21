package main

import (
	"fmt"

	catService "github.com/Justin-K-Ellis/cat-simulator.go/cat-service"
)



func main() {
	fmt.Println("Hello, cats!")
	mou := catService.Create("Moucha", "black and white", "male")
	description := catService.Describe(&mou)
	fmt.Println(description)
}