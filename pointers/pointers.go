// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare and initialize a variable of type int with the value of 20. Display
// the _address of_ and _value of_ the variable.
//
// Declare and initialize a pointer variable of type int that points to the last
// variable you just created. Display the _address of_ , _value of_ and the
// _value that the pointer points to_.
package main

// Add imports.

func main1() {

	age := 20

	var copyA *int = &age

	println("count:\tAddr OF[", &copyA, "]\tValue Of[", copyA, "]\tPointer value Of[", *copyA, "]")

}
