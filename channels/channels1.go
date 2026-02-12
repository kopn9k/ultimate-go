// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Write a program where two goroutines pass an integer back and forth
// ten times. Display when each goroutine receives the integer. Increment
// the integer with each pass. Once the integer equals ten, terminate
// the program cleanly.
package main

import (
	"fmt"
	"sync"
)

// Add imports.

func main() {

	// Create an unbuffered channel.
	ch := make(chan int)

	// Create the WaitGroup and add a count
	// of two, one for each goroutine.
	var wg sync.WaitGroup
	wg.Add(2)

	// Launch the goroutine and handle Done.
	go func ()  {
		goroutine(ch)
		wg.Done()
	}()

	// Launch the goroutine and handle Done.
	go func ()  {
		goroutine(ch)
		wg.Done()
	}()

	// Send a value to start the counting.
	ch <- 0

	// Wait for the program to finish.
	wg.Wait()
}

// goroutine simulates sharing a value.
func goroutine(ch chan int) {
	for v := range ch {
		fmt.Println("recieved", v)
		if v == 10 {
			fmt.Println("Value is 10, closing channel")
			close(ch)
			return
		} 
		ch <- (v + 1)
	}

}
