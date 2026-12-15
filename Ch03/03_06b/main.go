package main

import (
	"fmt"
)

func main() {
	fmt.Println("Structs")
	poodle := Dog{
		Breed:  "Poodle",
		Age:    3,
		Weight: 25.5,
	}
	sausage := Dog{"Sausage Dog", 5, 15.0}
	fmt.Printf("Poodle Dog: %+v\n", poodle)
	fmt.Printf("Sausage Dog: %+v\n", sausage)
}

type Dog struct {
	Breed  string
	Age    int
	Weight float32
}
