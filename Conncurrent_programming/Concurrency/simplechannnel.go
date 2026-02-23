package main

import (
	"fmt"
	"time"
)

func main() {
	c := make(chan int) //makes the channel to communicate over
	for i := 0; i < 5; i++ {
		go sleeepyGopher(i, c)
	}
	for i := 0; i < 5; i++ {
		gopherID := <-c
		fmt.Println("gopher", gopherID, "has finished sleeping")
	}
}

func sleeepyGopher(id int, c chan int) { //Declares the channel as an argument
	time.Sleep(3 * time.Second)
	fmt.Println("... ", id, " snore ...")
	c <- id //send a value back to main
}
