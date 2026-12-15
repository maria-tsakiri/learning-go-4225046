package codechallenge

// convert slices of simple values to slice of objects.
//
// Change these boolean values to control whether you see 
// the expected answer and/or hints.
const showExpectedResult = false;
const showHints = false;

// slicesToObjects() returns a slice of Color objects
func slicesToObjects(colorNames []string, hexValues []int) []Color {
    // Your code goes here.
    // Create a slice of Color objects
    return make([]Color, 0)
}

type Color struct {
	Name string
	Hex  int
}