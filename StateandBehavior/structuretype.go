//If you need multiple structures with the same fields, you can define a type, much like
//the celsius type in lesson 13. The location type declared in the following listing is used to
//place the Spirit rover at Columbia Memorial Station and the Opportunity rover at Chal
//lenger Memorial Station

package main

import "fmt"

func main() {
	type location struct {
		lat  float64
		long float64
	}

	var spirit location //reusing the location type
	spirit.lat = -14.5684
	spirit.long = 175.472636

	var opportunity location //reuses location type
	opportunity.lat = -1.9462
	opportunity.long = 354.4734

	fmt.Println(spirit, opportunity)

}
