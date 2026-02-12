// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare a struct type and create a value of this type. Declare a function
// that can change the value of some field in this struct type. Display the
// value before and after the call to your function.
package main

import "fmt"

type user struct {
	name  string
	email string
	age   int
}

// Create a function that changes the value of one of the user fields.
func incrementAge(u *user, age int) {
	u.age = age
}

func main() {

	pasha := user{
		name:  "pasha",
		email: "p@m.com",
		age:   17,
	}

	fmt.Printf("%p\n", pasha)

	incrementAge(&pasha, 18)

	fmt.Printf("%p\n", pasha)
}
