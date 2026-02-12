// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare an untyped and typed constant and display their values.
//
// Multiply two literal constants into a typed variable and display the value.
package main

// Add imports.

const (

	server = "localhost"
	port int = 8080
)

func main() {

	println(server, port)

	const first = 3
	const second float64 = 0.3

	var answer = first / second

	println(answer)
}
