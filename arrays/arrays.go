// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare an array of 5 strings with each element initialized to its zero value.
//
// Declare a second array of 5 strings and initialize this array with literal string
// values. Assign the second array to the first and display the results of the first array.
// Display the string value and address of each element.
package main

import "fmt"

func main() {

	var fruits [4]string

	names := [4]string {"polina", "ya", "tebya", "lubly"}

	fruits = names

	for i, fruit := range fruits {
		fmt.Println("i: ", i)
		fmt.Println("element: ", fruit, ", adress: ", &fruits[i])
	} 

}
