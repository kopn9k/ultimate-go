//go:build OMIT || nobuild

// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Declare a struct that represents a baseball player. Include name, atBats and hits.
// Declare a method that calculates a player's batting average. The formula is hits / atBats.
// Declare a slice of this type and initialize the slice with several players. Iterate over
// the slice displaying the players name and batting average.
package main

import "fmt"

// Add imports.

type BaseballPlayer struct {
	name string
	atBats int
	hits int
}


func (player *BaseballPlayer) average() {
	player.name = "update"
}

func main() {

	players := []BaseballPlayer{
		{"pasha", 10, 7},
		{"stepan", 2, 5},
		{"polina", 1, 3},

	}

	for i := range players {
		players[i].average()
	}

	for i := range players {
		fmt.Println(players[i])
	}
}
