// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare and make a map of integer values with a string as the key. Populate the
// map with five values and iterate over the map to display the key/value pairs.
package main

import "fmt"

func main() {

	dictionary := make(map[string]int)

	dictionary["Polina"] = 21
	dictionary["Pasha"] = 26

	for key, value := range dictionary {
		fmt.Println(key, value)
	}

	bol, doc := dictionary["asd"]
	fmt.Println(bol, doc)
}
