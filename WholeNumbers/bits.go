// To understand why integers wrap, take a look at the bits. The %b format verb will show
// you the bits for an integer value. Like other format verbs, %b can be zero padded to a
// minimum length, as you can see in this listing.
package main

import "fmt"

func main() {
	var green uint8 = 3
	fmt.Printf("%08b\n", green)
	green++
	fmt.Printf("%08b\n", green)

}
