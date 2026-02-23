//Unless you initialize them with a composite 
//literal, maps need to be allocated with the make built-in function.

// /As with slices, specifying an initial size for a map can save the computer some
//work later when the map gets bigger.
package main

import "fmt"

func main {
	temperatures :=  []float64 {
		-28.0, 32.0, -31.0, -29.0, -23.0, -29.0, -28.0, -33.0,
	}

	frequency := make(map[float64] int)
	for _, t := range temperatures {
		frequency[t]++
	}
	for t, num := range frequency {
		fmt.Printf("%+.2f occurs %d times\n", t, num)
	}
}