//Composite literals for initializing structures come in two different forms. In listing 21.3,
//the opportunity and insight variables are initialized using field-value pairs. Fields may be
//in any order, and fields that aren’t listed will retain the zero value for their type. This
//form tolerates change and will continue to work correctly even if fields are added to the
//structure or if fields are reordered. If location gained an altitude field, both opportunity
//and insight would default to an altitude of zero.

package main

import "fmt"

func main() {
	type location struct {
		lat, long float64
	}
	opportunity := location{lat: -1.9462, long: 354.4734} //composite literal
	fmt.Println(opportunity)

	insight := location{lat: 4.5, long: 135} //composite literal
	fmt.Printf("%+v\n", insight)

	//Printing the field names together with the structure using + on the %v format verb
}
