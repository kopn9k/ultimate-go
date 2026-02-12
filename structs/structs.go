// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare a struct type to maintain information about a user (name, email and age).
// Create a value of this type, initialize with values and display each field.
//
// Declare and initialize an anonymous struct type with the same three fields. Display the value.
package main

import "fmt"

type user struct {
	name  string
	email string
	age   int
}

func main() {

	u := user{
		name:  "pasha",
		email: "h@com",
		age:   26,
	}

	fmt.Println("user: ", u)

	u1 := struct{
		name string
		email string
		age int
	} {
		name: "pasha",
		email: "a@mail.com",
		age: 27,
	}

	fmt.Println("user 1: ", u1)
}
