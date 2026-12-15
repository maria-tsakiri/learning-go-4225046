package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Maps")

	states := map[string]string{
		"California": "Sacramento",
		"Texas":      "Austin",
		"Florida":    "Tallahassee",
	}
	states["New York"] = "Albany"
	fmt.Println("States map", states)
	delete(states, "Florida")
	fmt.Println("States map after deletion", states)

	keysSlice := make([]string, len(states))
	i := 0
	for _, value := range states { // this iteration is for key value pair off the states .
		keysSlice[i] = value
		i++
	}

	fmt.Println("Keys slice", keysSlice)
	sort.Strings(keysSlice)
	fmt.Println("Sorted keys slice", keysSlice)
	// or it could also be
	/*
		j := 0
		for key := range states { // this iteration is for key value pair off the states .
			keysSlice[j] = states[key]
			j++
		}*/
}
