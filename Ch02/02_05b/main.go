package main

import (
	"fmt"
	"math"
)

func main() {

	f1, f2, f3 := 23.5, 65.1, 76.3
	sum := f1 + f2 + f3
	fmt.Printf("Float sum %v\n", sum)
	fmt.Printf("Float sum with 3 decinal places: %.3f\n", sum)
	rounded := math.Round(sum * 100)
	fmt.Printf("Rounded sum: %v\n", rounded)
	roundedFloat := float64(rounded) / 100
	fmt.Printf("Rounded float sum: %v\n", roundedFloat)
}
