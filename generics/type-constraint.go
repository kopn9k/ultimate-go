
package main

import (
	"fmt"
)
// Declare an interface named copyer that creates a constraint on
// string and int.
type copyer interface {
	string | int
}

// Implement a generic function named copyfy that accepts a slice of some
// type T but constrained on the copyer interface.
func copyfy[T copyer](s []T) []T {
	result := make([]T, len(s))

	copy(result, s)

	return result
}

func main() {

	// Construct a slice of string with three values.
	str := []string{"A", "B", "C"}

	// Call the copyfy function to make a copy of the slice.
	cp := copyfy(str)

	// Display the slice and the copy.
	fmt.Println("origin:", str)
	fmt.Println("copy:", cp)

	// Construct a slice of int with three values.
	ints := []int{1, 2, 3}

	// Call the copyfy function to make a copy of the slice.
	cp1 := copyfy(ints)

	// Display the slice and the copy.
	fmt.Println("origin:", ints)
	fmt.Println("copy:", cp1)
}
