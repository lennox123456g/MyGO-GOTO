// Printf with the %f for
//matting verb to specify the number of digits, as the following listing shows.

// bUT
// using Print or Println with floating-point types, the default behavior is to display
// as many digits as possible.
package main

import (
	"fmt"
)

func main() {
	third := 1.0 / 3
	fmt.Println(third)
	fmt.Printf("%v\n", third)
	fmt.Printf("%f\n", third)
	fmt.Printf("%.3f\n", third)
	fmt.Printf("%.4f\n", third)
}
