//checking times at wich each goroutine finished

//We can find out which ones finish first by passing an argument to each goroutine. Pass
//ing an argument to a goroutine is like passing an argument to any function: the value is
//copied and passed as a parameter.

package main

import (
	"fmt"
	"time"
)

func main() {
	for i := 0; i < 5; i++ {
		go sleepyGophersy(i)
	}
	time.Sleep(4 * time.Second)
}

func sleepyGophersy(id int) {
	time.Sleep(3 * time.Second)
	fmt.Println("...snore...", id, "snore ...")
}
