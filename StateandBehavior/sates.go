//In Go, values represent state, such as whether a
//door is opened or closed. Functions and methods
//define behavior—actions on state, such as opening a door

//Whereas collections are of the same type, structures allow you to
//group disparate things together.

// USING STRUCTURES
package main

import "fmt"

func main() {
	var curiosity struct {
		lat  float64
		long float64
	}

	//Assigning valus to fields of the structure
	curiosity.lat = -4.5895
	curiosity.long = 137.4417

	fmt.Println(curiosity.lat, curiosity.long)
	fmt.Println(curiosity)
}
