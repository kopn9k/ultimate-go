
// Create a package named toy with a single exported struct type named Toy. Add
// the exported fields Name and Weight. Then add two unexported fields named
// onHand and sold. Declare a factory function called New to create values of
// type toy and accept parameters for the exported fields. Then declare methods
// that return and update values for the unexported fields.
//
// Create a program that imports the toy package. Use the New function to create a
// value of type toy. Then use the methods to set the counts and display the
// field values of that toy value.
package main

import (
	"fmt"
	"example.com/toy"
)

func main() {

	// Use the New function from the toy package to create a value of
	// type toy.
	t := toy.New("rabbit", 3)

	t.UpdateOnHand(5)
	t.UpdateSold(10)

	// Use the methods from the toy value to set some initialize
	// values.

	// Display each field separately from the toy value.
	fmt.Println("Name:", t.Name)
	fmt.Println("Weight:", t.Weight)
	fmt.Println("Sold:", t.Sold())
	fmt.Println("OnHand:", t.OnHand())

}