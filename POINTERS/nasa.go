//Poiters for pointing

// pointing at whoever fills the role
// Decklring a ponter
package main

import (
	"fmt"
)

func main() {
	var administrator *string
	scolese := "Christopher J.Scolese"
	administrator = &scolese
	fmt.Println(*administrator)

	bolden := "charles F.Bolden"
	administrator = &bolden

	fmt.Println(*administrator)
}
