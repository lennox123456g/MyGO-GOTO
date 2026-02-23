//A program showing five sleepyGopher routines .They all
//sleep for three seconds and then print the same thing

package main

import (
	"fmt"
	"time"
)

func main() {
	for i := 0; i < 5; i++ {
		go sleepyGophers()
	}
	time.Sleep(4 * time.Second)
}

func sleepyGophers() {
	time.Sleep(3 * time.Second)
	fmt.Println("...snore...")
}
