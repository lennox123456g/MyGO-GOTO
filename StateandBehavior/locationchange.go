// an incereat in a value when one moves to another location
// so we assign and increease
package main

import "fmt"

func main() {
	type location struct {
		lat, long float64
	}
	opportunity := location{lat: -1.9462, long: 354.4734} //composite literal
	fmt.Println(opportunity)

	insight := location{lat: 4.5, long: 135} //composite literal
	//without fielfd names
	fmt.Println(insight)
	//with field nmes printed out
	fmt.Printf("%+v\n", insight)

	//Printing the field names together with the structure using + on the %v format verb

	bradbury := location{-4.5895, 137.4417}
	curiosity := bradbury
	curiosity.long += 0.0106
	fmt.Println(bradbury, curiosity)
}
