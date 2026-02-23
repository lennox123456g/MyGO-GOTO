//Showing itegers wraping around when there range is exceeded

// An 8-bit unsigned integer (uint8) has a range of 0–255. Incrementing beyond 255 will
// wrap back to 0. The following listing increments both signed and unsigned 8-bit inte
// gers, causing them to wrap around.
package main

//

import "fmt"

func main() {
	var red uint8 = 255
	red++
	fmt.Println(red)

	var number int8 = 127
	number++
	fmt.Println(number)

}
