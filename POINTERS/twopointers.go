// Assigning major to  to administarator results in a new pointer that is also pointing  at thebolden string

//Poiters for pointing

// pointing at whoever fills the role
// Decklring a ponter

//Charles Bolden became the administrator of NASA on July 17, 2009. He was preceded
//by Christopher Scolese. By representing the administrator role with a pointer, the fol
//lowing listing can point administrator at whoever fills the role

package main

import (
	"fmt"
)

func main() {
	var administrator *string          //administrator isa pointer of type string
	scolese := "Christopher J.Scolese" // &scolese gets scolese's address, stored in administrator
	administrator = &scolese
	fmt.Println(*administrator) // *administrator dereferences the pointer to get the value

	bolden := "charles F.Bolden"
	administrator = &bolden

	fmt.Println(*administrator)

	//It’s also possible to dereference administrator to change the value of bolden indirectly:
	*administrator = "Maj. Gen. Charles Frank Bolden Jr."
	fmt.Println(bolden)

	//Assigning major to administrator results in a new pointer that’s also pointing at the bolden string
	major := administrator            //variable to a pointer create a new pointer
	*major = "Major Frank Bolden Jr." //new pointer
	fmt.Println(bolden)

	//The major and administrator pointers both hold the same memory address and therefore
	//are equal:
	fmt.Println(administrator == major)

	//Now administrator belongd to light foot alone
	lightfoot := "Robert M. Lightfoot Jr."
	administrator = &lightfoot
	fmt.Println(administrator == major) //flas since now administaratos is ++ lightfoot

	charles := *major
	*major = "Charles Bolden"
	fmt.Println(charles)
	fmt.Println(bolden)
}
