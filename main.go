package main

import (
	"fmt"
	"time"
)

func say(s string, delay int) {
	for i := 0; i < 3; i++ {
		fmt.Println(s)
		time.Sleep(time.Duration(delay) * time.Second) // Pause for a second
	}
}

func main() {
	// This new goroutine runs concurrently with the calling one
	go say("world", 1)

	// This is still going to run in the same way as before, synchronously
	say("hello", 2)
}
