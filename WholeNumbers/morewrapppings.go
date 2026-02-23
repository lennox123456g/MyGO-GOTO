//Showing itegers wraping around when there range is exceeded

// An 8-bit unsigned integer (uint8) has a range of 0–255. Incrementing beyond 255 will
// wrap back to 0. The following listing increments both signed and unsigned 8-bit inte
// gers, causing them to wrap around.
package main

//

import "fmt"

func main() {
	// add a number larger than one
	var red uint8 = 255
	red += 2
	fmt.Println(red)

	var number int8 = 127
	number += 3
	fmt.Println(number)

	// wrap the other way
	red = 0
	red--
	fmt.Println(red)

	number = -128
	number--
	fmt.Println(number)

	// wrapping with a 16-bit unsigned integer
	var green uint16 = 65535
	green++
	fmt.Println(green)

}
