// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare an interface named speaker with a method named speak. Declare a struct
// named english that represents a person who speaks english and declare a struct named
// chinese for someone who speaks chinese. Implement the speaker interface for each
// struct using a value receiver and these literal strings "Hello World" and "你好世界".
// Declare a variable of type speaker and assign the address of a value of type english
// and call the method. Do it again for a value of type chinese.
//
// Add a new function named sayHello that accepts a value of type speaker.
// Implement that function to call the speak method on the interface value. Then create
// new values of each type and use the function.
package main

import "fmt"

// Add imports.

type speaker interface {
	speak()
}

type english struct {
	name string
}

type chinese struct {
	name string
}

func (e english) speak() {
	fmt.Println(e.name, "Hello World")
}

func (c *chinese) speak() {
	fmt.Println(c.name, "你好世界")
}

// sayHello accepts values of the speaker type.
func sayHello(sp speaker) {
	sp.speak()
}

func main() {

	var sp speaker

	eng := english {
		name: "Pasha",
	}

	sp = eng

	sp.speak()

	chn := chinese {
		name: "Polina",
	}

	sp = &chn

	sp.speak()

	eng = english {
		name: "Pasha1",
	}

	chn = chinese {
		name: "Polina1",
	}

	sayHello(eng)
	sayHello(chn)

}
