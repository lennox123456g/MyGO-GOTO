// not logical operator (!) flips a Boolean value from false to true or vice versa.
package main

import (
	"fmt"
)

func main() {
	var haveTorch = true
	var litTorch = false

	if !haveTorch || !litTorch {
		fmt.Println("Nothing to see here")
	}
}
