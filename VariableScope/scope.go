// In Go, scopes tend to begin and end along the lines of curly braces {}. In the following
// listing, the main function begins a scope, and the for loop begins a nested scope
package main

import (
	"fmt"
	"math/rand"
)

func main() { //scope starts and edns alont these curly braces
	var count = 0
	for count < 10 { //new scope
		var num = rand.Intn(10) + 1
		fmt.Println(num)
		count++
	} //Scope ends
}
