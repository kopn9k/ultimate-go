// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Implement a generic map type.
package main

import "fmt"

// Declare a generic type named keymap that uses an underlying type of map
// with a key of type string and a value of some type T.
type keymap[T any] map[string]T

// Implement a method named set that accepts a key of type string and a value
// of type T.
func (m keymap[T]) set(key string, value T) {
	m[key] = value
}

// Implement a method named get that accepts a key of type string and return
// a value of type T and true or false if the key is found.
func (m keymap[T]) get(key string) (T, bool) {
	value, bol := m[key]
	return value, bol
}

func main() {
	// Construct a value of type keymap that stores integers.
	 km := make(keymap[int])

	// Add a value with key "jack" and a value of 10.
	km.set("jack", 10)

	// Add a value with key "jill" and a value of 20.
	km.set("jill", 20)

	// Get the value for "jack" and verify it's found.
	if v, bol := km.get("jack"); bol {
		fmt.Println(v)
	}

	// Print the value for the key "jack".

	// Get the value for "jill" and verify it's found.
	if v, bol := km.get("jill"); bol {
		fmt.Println(v)
	}

	// Print the value for the key "jill".
		if v, bol := km.get("pasha"); bol {
		fmt.Println(v)
	}
}
