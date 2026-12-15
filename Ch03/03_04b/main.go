package main

import (
	"fmt"
	"sort"
)

func main() {
	// This is an array
	var colorsArray = [3]string{"Red", "Green", "Blue"}
	// This is a slice which is initially empty, nil
	var colourSlicesEmpty []string
	// By adding into this slice, Go is using a backing array , where it stores , red, green and blue
	colourSlicesEmpty = append(colourSlicesEmpty, "Red", "Green", "Blue")
	// By appending again , another backing array is created copying across from the initial one and then adding the extra .
	// Every append is done like this and can be saved by knowing the size of array required from the beginning .
	colourSlicesEmpty = append(colourSlicesEmpty, "Yellow", "Purple", "Orange", "Pink", "Brown", "Black", "White")
	// This is a slice of minimum length 0 and capacity 5
	var colourSlices = make([]string, 0, 5)
	// now this slice is bigger than the original capacity requested. So this will recreacte another slice of 10 elements . Will return the pointer to the first memory allocation
	// of the new slice . Leaving the previous one to be collected by the garbage collector as no vars will be referencing it .
	colourSlices = append(colourSlices, "Red", "Green", "Blue", "Yellow", "Purple", "Orange", "Pink", "Brown", "Black", "White")
	fmt.Println(colorsArray)
	fmt.Println(colourSlices)

	colourSlices = removeFromSlice(colourSlices, 2)
	fmt.Println("Slices	after removal:", colourSlices)

	colourSlices = removeFromSlice(colourSlices, 0)
	sort.Strings(colourSlices)
	fmt.Println("Slices	after sorting:", colourSlices)

}

func removeFromSlice(slice []string, index int) []string {
	// slice[:index] - is the slice before index . i.e index=1
	//colourSlices[:1] = ["Red"]
	// slice[index+1:] - is the slice after index . i.e index=1
	//colourSlices[2:] = ["Blue", "Yellow", "Purple", "Orange", "Pink", "Brown", "Black", "White"]
	return append(slice[:index], slice[index+1:]...)
}
