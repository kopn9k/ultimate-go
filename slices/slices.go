// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare a nil slice of integers. Create a loop that appends 10 values to the
// slice. Iterate over the slice and display each value.
//
// Declare a slice of five strings and initialize the slice with string literal
// values. Display all the elements. Take a slice of index one and two
// and display the index position and value of each element in the new slice.
package main

import "fmt"

func main() {

	var slice []int

	for i := 0; i < 10; i++ {
		slice = append(slice, i)
	}

	fmt.Println(slice)

	var strings = []string{"A", "B", "C", "D", "E"}

	for i, sv := range strings {
		fmt.Println(i, sv)
	}

	var slice2 []string = strings[1:3]

	for i, sv := range slice2 {
		fmt.Println(i, sv)
	}
}
