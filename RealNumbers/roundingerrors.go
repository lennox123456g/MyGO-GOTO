//To minimize rounding errors, we recommend that you perform multiplication before
//division. The result tends to be more accurate that way, as demonstrated in the tempera
//ture conversion examples in the next two listings.

package main

import (
	"fmt"
)

func main() {
	celsius := 21.0
	fmt.Print((celsius/5.0*9.0)+32, "F\n")
	fmt.Print((9.0/5.0*celsius)+32, "F\n")

	//Now multiplication first
	fmt.Print((celsius*9.0/5.0)+32, "F\n")
}
