/*
	Channels:
		- Concurrent code needs to share data between execution context.
		- The design philosophy is to share memory by communicating.
		- Ownership transfer is explicit.
			- ch <- data (Done using it, you take it now).

	Channels vs. Mutex
		- Mutex: protecting a shared resource from concurrent access.
		- Channel: transferring data between goroutines, coordinating executions.
*/

package main

import (
	"fmt"
	"kenttonino/Labs-Golang/utils"
)

func sum(num_array []int, channel chan int) {
	sum := 0
	for _, value := range num_array {
		sum = sum + value
	}

	channel <- sum
}

func main() {
	utils.NewLine(2)

	// Setup the array and channel.
	num_array := []int{1, 2, 3, 4, 5, 6, 7}
	channel := make(chan int)

	// Should return 3.
	num_array_len := len(num_array) / 2
	fmt.Printf("num_array_len: %d \n", num_array_len)

	// Goroutine #1.
	// Sum of 1, 2, and 3.
	go sum(num_array[:num_array_len], channel)

	// Goroutine #2.
	// Sum of 4, 5, 6, and 7,
	go sum(num_array[num_array_len:], channel)

	// Values receive from channel.
	x := <-channel
	y := <-channel

	// We only have go routines, so this will result to asleep - deadlock error.
	// z := <-channel

	fmt.Printf("Goroutine #2: %d \n", x)
	fmt.Printf("Goroutine #1: %d \n", y)

	utils.NewLine(2)
}
