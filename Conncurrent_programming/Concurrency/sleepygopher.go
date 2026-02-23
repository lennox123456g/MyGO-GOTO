//The goroutine in listing 30.1 is similar to our sleepy gopher in the corner of the factory.
//He doesn’t do much, though where that Sleep statement is, he could be doing some seri
//ous thought (computation) instead. When the main function returns, all the goroutines in
//the program are immediately stopped, so we need to wait long enough to see the sleepy
//gopher print his “… snore …” message. We’ll wait for a little bit longer than necessary
//just to make sure.

//MY first goroutine

package main

import (
	"fmt"
	"time"
)

func main() {
	go sleepyGopher() //the goroutine is started
	time.Sleep(4 * time.Second)
} //When we get here, all the goroutines are stopped

func sleepyGopher() {
	time.Sleep(3 * time.Second) //the gopher sleeps
	fmt.Println("...snore...")
}
